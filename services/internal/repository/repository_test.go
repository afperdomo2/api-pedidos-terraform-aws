package repository

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"orders-api/internal/domain"
	"orders-api/internal/events"
	"orders-api/internal/idempotency"
	"orders-api/internal/outbox"
)

type fakeDynamoClient struct {
	got           *dynamodb.TransactWriteItemsInput
	err           error
	queryGot      *dynamodb.QueryInput
	queryOutput   *dynamodb.QueryOutput
	queryErr      error
	getItemGot    *dynamodb.GetItemInput
	getItemOutput *dynamodb.GetItemOutput
	getItemErr    error
}

func (f *fakeDynamoClient) TransactWriteItems(_ context.Context, params *dynamodb.TransactWriteItemsInput, _ ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error) {
	f.got = params
	if f.err != nil {
		return nil, f.err
	}
	return &dynamodb.TransactWriteItemsOutput{}, nil
}

func (f *fakeDynamoClient) Query(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
	f.queryGot = params
	if f.queryErr != nil {
		return nil, f.queryErr
	}
	if f.queryOutput == nil {
		return &dynamodb.QueryOutput{}, nil
	}
	return f.queryOutput, nil
}

func (f *fakeDynamoClient) GetItem(_ context.Context, params *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	f.getItemGot = params
	if f.getItemErr != nil {
		return nil, f.getItemErr
	}
	if f.getItemOutput == nil {
		return &dynamodb.GetItemOutput{}, nil
	}
	return f.getItemOutput, nil
}

func TestRepositoryCreateOrderWritesOrderItemsIdempotencyAndOutboxAtomically(t *testing.T) {
	now := time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)
	order, err := domain.NewOrder("customer-1", []domain.OrderItem{
		{SKU: "SKU-001", Quantity: 2, UnitPriceCents: 1599},
		{SKU: "SKU-002", Quantity: 1, UnitPriceCents: 500},
	}, domain.PaymentMethodCardOK, now)
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}

	fake := &fakeDynamoClient{}
	repo := NewRepository(fake, "orders-dev")
	idempotencyRecord := idempotency.NewRecord(
		order.CustomerID,
		"order-key-0001",
		"request-hash",
		201,
		[]byte(`{"orderId":"original-order"}`),
		order.CreatedAt,
	)

	if err := repo.CreateOrder(context.Background(), order, idempotencyRecord); err != nil {
		t.Fatalf("CreateOrder() error = %v", err)
	}
	if fake.got == nil {
		t.Fatal("TransactWriteItems was not called")
	}
	if len(fake.got.TransactItems) != 5 {
		t.Fatalf("len(TransactItems) = %d, want 5", len(fake.got.TransactItems))
	}

	for i, item := range fake.got.TransactItems {
		if item.Put == nil {
			t.Fatalf("TransactItems[%d].Put = nil", i)
		}
		if item.Put.TableName == nil || *item.Put.TableName != "orders-dev" {
			t.Errorf("TransactItems[%d].Put.TableName = %v, want orders-dev", i, item.Put.TableName)
		}
	}

	var meta orderMetaItem
	if err := attributevalue.UnmarshalMap(fake.got.TransactItems[0].Put.Item, &meta); err != nil {
		t.Fatalf("unmarshal meta: %v", err)
	}
	if meta.PK != "ORDER#"+order.OrderID || meta.SK != "META" {
		t.Errorf("meta keys = %q/%q, want ORDER#%s/META", meta.PK, meta.SK, order.OrderID)
	}
	if meta.EntityType != "Order" || meta.Status != "PENDING" {
		t.Errorf("meta entityType/status = %q/%q, want Order/PENDING", meta.EntityType, meta.Status)
	}
	if meta.TotalCents != 3698 {
		t.Errorf("meta.TotalCents = %d, want 3698", meta.TotalCents)
	}
	if meta.CreatedAt != "2026-12-19T20:00:00Z" || meta.UpdatedAt != "2026-12-19T20:00:00Z" {
		t.Errorf("meta timestamps = %q/%q, want 2026-12-19T20:00:00Z", meta.CreatedAt, meta.UpdatedAt)
	}

	var firstItem orderItemRecord
	if err := attributevalue.UnmarshalMap(fake.got.TransactItems[1].Put.Item, &firstItem); err != nil {
		t.Fatalf("unmarshal first item: %v", err)
	}
	if firstItem.PK != "ORDER#"+order.OrderID || firstItem.SK != "ITEM#SKU-001" {
		t.Errorf("first item keys = %q/%q", firstItem.PK, firstItem.SK)
	}
	if firstItem.EntityType != "OrderItem" || firstItem.SKU != "SKU-001" {
		t.Errorf("first item entityType/sku = %q/%q", firstItem.EntityType, firstItem.SKU)
	}
	if firstItem.Quantity != 2 || firstItem.UnitPriceCents != 1599 || firstItem.LineTotalCents != 3198 {
		t.Errorf("first item values = %+v", firstItem)
	}

	var storedIdempotencyRecord idempotencyItemRecord
	if err := attributevalue.UnmarshalMap(fake.got.TransactItems[3].Put.Item, &storedIdempotencyRecord); err != nil {
		t.Fatalf("unmarshal idempotency record: %v", err)
	}
	if storedIdempotencyRecord.PK != "IDEMPOTENCY#customer-1#order-key-0001" || storedIdempotencyRecord.SK != "META" {
		t.Errorf("idempotency keys = %q/%q", storedIdempotencyRecord.PK, storedIdempotencyRecord.SK)
	}
	if storedIdempotencyRecord.EntityType != "Idempotency" ||
		storedIdempotencyRecord.CustomerID != "customer-1" ||
		storedIdempotencyRecord.IdempotencyKey != "order-key-0001" ||
		storedIdempotencyRecord.RequestHash != "request-hash" {
		t.Errorf("idempotency identity/hash = %+v", storedIdempotencyRecord)
	}
	if storedIdempotencyRecord.ResponseStatus != 201 ||
		storedIdempotencyRecord.ResponseBody != `{"orderId":"original-order"}` ||
		storedIdempotencyRecord.ExpiresAt != idempotencyRecord.ExpiresAt {
		t.Errorf("idempotency response/expiry = %+v", storedIdempotencyRecord)
	}

	idempotencyPut := fake.got.TransactItems[3].Put
	if idempotencyPut.ConditionExpression == nil ||
		*idempotencyPut.ConditionExpression != "attribute_not_exists(PK) OR expiresAt < :now" {
		t.Errorf("idempotency condition = %v, want attribute_not_exists(PK) OR expiresAt < :now", idempotencyPut.ConditionExpression)
	}
	nowValue, ok := idempotencyPut.ExpressionAttributeValues[":now"].(*types.AttributeValueMemberN)
	if !ok {
		t.Fatalf("idempotency :now value = %#v, want numeric attribute", idempotencyPut.ExpressionAttributeValues[":now"])
	}
	if nowUnix, err := strconv.ParseInt(nowValue.Value, 10, 64); err != nil || nowUnix <= 0 {
		t.Errorf("idempotency :now value = %q, want Unix seconds", nowValue.Value)
	}

	var storedOutbox outboxItemRecord
	if err := attributevalue.UnmarshalMap(fake.got.TransactItems[4].Put.Item, &storedOutbox); err != nil {
		t.Fatalf("unmarshal outbox event: %v", err)
	}
	if storedOutbox.PK != "OUTBOX#"+storedOutbox.EventID || storedOutbox.SK != "META" {
		t.Errorf("outbox keys = %q/%q", storedOutbox.PK, storedOutbox.SK)
	}
	if storedOutbox.EventID == "" || storedOutbox.EntityType != "OutboxEvent" ||
		storedOutbox.EventType != events.OrderCreatedType || storedOutbox.AggregateID != order.OrderID {
		t.Errorf("outbox identity/type = %+v", storedOutbox)
	}
	if storedOutbox.Status != outbox.OutboxStatusPending ||
		storedOutbox.CreatedAt != order.CreatedAt.UTC().Format(time.RFC3339) ||
		storedOutbox.ExpiresAt != order.CreatedAt.UTC().Add(outboxTTL).Unix() {
		t.Errorf("outbox status/timestamps = %+v", storedOutbox)
	}

	detail := storedOutbox.Detail
	if detail.SchemaVersion != events.OrderEventSchemaVersion ||
		detail.EventID != storedOutbox.EventID ||
		detail.OrderID != order.OrderID ||
		detail.CustomerID != order.CustomerID ||
		detail.Status != domain.OrderStatusPending ||
		detail.TotalCents != order.TotalCents ||
		detail.Currency != order.Currency ||
		detail.PaymentMethod != order.PaymentMethod ||
		detail.OccurredAt != order.CreatedAt.UTC().Format(time.RFC3339) {
		t.Errorf("outbox detail = %+v", detail)
	}
	expectedEventItems := []events.OrderCreatedItem{
		{
			SKU:            "SKU-001",
			Quantity:       2,
			UnitPriceCents: 1599,
			LineTotalCents: 3198,
		},
		{
			SKU:            "SKU-002",
			Quantity:       1,
			UnitPriceCents: 500,
			LineTotalCents: 500,
		},
	}
	if !reflect.DeepEqual(detail.Items, expectedEventItems) {
		t.Errorf("outbox detail items = %+v", detail.Items)
	}

	detailJSON, err := json.Marshal(detail)
	if err != nil {
		t.Fatalf("marshal outbox detail as JSON: %v", err)
	}
	var detailFields map[string]json.RawMessage
	if err := json.Unmarshal(detailJSON, &detailFields); err != nil {
		t.Fatalf("unmarshal outbox detail JSON: %v", err)
	}
	for _, field := range []string{
		"schemaVersion", "eventId", "orderId", "customerId", "status",
		"items", "totalCents", "currency", "paymentMethod", "occurredAt",
	} {
		if _, ok := detailFields[field]; !ok {
			t.Errorf("serialized outbox detail is missing field %q", field)
		}
	}
	if len(detailFields) != 10 {
		t.Errorf("serialized outbox detail has %d fields, want 10", len(detailFields))
	}
}

func TestRepositoryCreateOrderPropagatesDynamoError(t *testing.T) {
	now := time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)
	order, err := domain.NewOrder("customer-1", []domain.OrderItem{
		{SKU: "SKU-001", Quantity: 1, UnitPriceCents: 100},
	}, domain.PaymentMethodCardOK, now)
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}

	fake := &fakeDynamoClient{err: errors.New("dynamo unavailable")}
	repo := NewRepository(fake, "orders-dev")
	record := idempotency.NewRecord("customer-1", "order-key-0001", "hash", 201, []byte("{}"), order.CreatedAt)

	if err := repo.CreateOrder(context.Background(), order, record); err == nil {
		t.Fatal("CreateOrder() error = nil, want error")
	}
}

func TestRepositoryCreateOrderMapsIdempotencyTransactionConditionFailure(t *testing.T) {
	now := time.Now().UTC()
	order, err := domain.NewOrder("customer-1", []domain.OrderItem{
		{SKU: "SKU-001", Quantity: 1, UnitPriceCents: 100},
	}, domain.PaymentMethodCardOK, now)
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}

	fake := &fakeDynamoClient{
		err: &types.TransactionCanceledException{
			CancellationReasons: []types.CancellationReason{
				{Code: aws.String("None")},
				{Code: aws.String("None")},
				{Code: aws.String("ConditionalCheckFailed")},
				{Code: aws.String("None")},
			},
		},
	}
	repo := NewRepository(fake, "orders-dev")
	record := idempotency.NewRecord("customer-1", "order-key-0001", "hash", 201, []byte("{}"), now)

	err = repo.CreateOrder(context.Background(), order, record)
	if !errors.Is(err, domain.ErrIdempotencyKeyAlreadyUsed) {
		t.Fatalf("CreateOrder() error = %v, want ErrIdempotencyKeyAlreadyUsed", err)
	}
}

func TestRepositoryCreateOrderDoesNotMapOtherTransactionCancellation(t *testing.T) {
	now := time.Now().UTC()
	order, err := domain.NewOrder("customer-1", []domain.OrderItem{
		{SKU: "SKU-001", Quantity: 1, UnitPriceCents: 100},
	}, domain.PaymentMethodCardOK, now)
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}

	fake := &fakeDynamoClient{
		err: &types.TransactionCanceledException{
			CancellationReasons: []types.CancellationReason{
				{Code: aws.String("TransactionConflict")},
				{Code: aws.String("None")},
				{Code: aws.String("None")},
				{Code: aws.String("None")},
			},
		},
	}
	repo := NewRepository(fake, "orders-dev")
	record := idempotency.NewRecord("customer-1", "order-key-0001", "hash", 201, []byte("{}"), now)

	err = repo.CreateOrder(context.Background(), order, record)
	if err == nil {
		t.Fatal("CreateOrder() error = nil, want transaction error")
	}
	if errors.Is(err, domain.ErrIdempotencyKeyAlreadyUsed) {
		t.Fatalf("CreateOrder() error = %v, must not map unrelated transaction cancellation", err)
	}
}

func TestRepositoryCreateOrderMapsConditionalCheckFailedException(t *testing.T) {
	now := time.Now().UTC()
	order, err := domain.NewOrder("customer-1", []domain.OrderItem{
		{SKU: "SKU-001", Quantity: 1, UnitPriceCents: 100},
	}, domain.PaymentMethodCardOK, now)
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}

	fake := &fakeDynamoClient{err: &types.ConditionalCheckFailedException{}}
	repo := NewRepository(fake, "orders-dev")
	record := idempotency.NewRecord("customer-1", "order-key-0001", "hash", 201, []byte("{}"), now)

	err = repo.CreateOrder(context.Background(), order, record)
	if !errors.Is(err, domain.ErrIdempotencyKeyAlreadyUsed) {
		t.Fatalf("CreateOrder() error = %v, want ErrIdempotencyKeyAlreadyUsed", err)
	}
}

func TestRepositoryCreateOrderRejectsEmptyItems(t *testing.T) {
	repo := NewRepository(&fakeDynamoClient{}, "orders-dev")

	err := repo.CreateOrder(context.Background(), domain.Order{OrderID: "order-1"}, idempotency.Record{})
	if err == nil {
		t.Fatal("CreateOrder() error = nil, want error")
	}
}

func TestRepositoryCreateOrderRejectsMismatchedIdempotencyCustomer(t *testing.T) {
	repo := NewRepository(&fakeDynamoClient{}, "orders-dev")
	order, err := domain.NewOrder("customer-1", []domain.OrderItem{
		{SKU: "SKU-001", Quantity: 1, UnitPriceCents: 100},
	}, domain.PaymentMethodCardOK, time.Now())
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}

	record := idempotency.NewRecord("other-customer", "order-key-0001", "hash", 201, []byte("{}"), order.CreatedAt)
	if err := repo.CreateOrder(context.Background(), order, record); err == nil {
		t.Fatal("CreateOrder() error = nil, want mismatched customer error")
	}
}

func TestRepositoryGetIdempotencyRecord(t *testing.T) {
	record := idempotencyItemRecord{
		PK:             "IDEMPOTENCY#customer-1#order-key-0001",
		SK:             "META",
		EntityType:     "Idempotency",
		CustomerID:     "customer-1",
		IdempotencyKey: "order-key-0001",
		RequestHash:    "request-hash",
		ResponseStatus: 201,
		ResponseBody:   `{"orderId":"order-1"}`,
		CreatedAt:      "2026-12-19T20:00:00Z",
		ExpiresAt:      1797710400,
	}
	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		t.Fatalf("marshal idempotency record: %v", err)
	}

	fake := &fakeDynamoClient{
		getItemOutput: &dynamodb.GetItemOutput{Item: item},
	}
	repo := NewRepository(fake, "orders-dev")

	got, err := repo.GetIdempotencyRecord(context.Background(), "customer-1", "order-key-0001")
	if err != nil {
		t.Fatalf("GetIdempotencyRecord() error = %v", err)
	}
	if fake.getItemGot == nil {
		t.Fatal("GetItem was not called")
	}
	if fake.getItemGot.TableName == nil || *fake.getItemGot.TableName != "orders-dev" {
		t.Errorf("GetItem.TableName = %v, want orders-dev", fake.getItemGot.TableName)
	}
	if fake.getItemGot.ConsistentRead == nil || !*fake.getItemGot.ConsistentRead {
		t.Error("GetItem.ConsistentRead = false, want true")
	}
	pk, ok := fake.getItemGot.Key["PK"].(*types.AttributeValueMemberS)
	if !ok || pk.Value != record.PK {
		t.Errorf("GetItem PK = %#v, want %q", fake.getItemGot.Key["PK"], record.PK)
	}
	sk, ok := fake.getItemGot.Key["SK"].(*types.AttributeValueMemberS)
	if !ok || sk.Value != record.SK {
		t.Errorf("GetItem SK = %#v, want %q", fake.getItemGot.Key["SK"], record.SK)
	}
	if got.CustomerID != record.CustomerID ||
		got.Key != record.IdempotencyKey ||
		got.RequestHash != record.RequestHash ||
		got.ResponseStatus != record.ResponseStatus ||
		got.ResponseBody != record.ResponseBody ||
		got.CreatedAt != record.CreatedAt ||
		got.ExpiresAt != record.ExpiresAt {
		t.Errorf("GetIdempotencyRecord() = %+v, want record fields from DynamoDB", got)
	}
}

func TestRepositoryGetIdempotencyRecordNotFound(t *testing.T) {
	repo := NewRepository(&fakeDynamoClient{}, "orders-dev")

	_, err := repo.GetIdempotencyRecord(context.Background(), "customer-1", "missing-key")
	if !errors.Is(err, domain.ErrIdempotencyRecordNotFound) {
		t.Fatalf("GetIdempotencyRecord() error = %v, want ErrIdempotencyRecordNotFound", err)
	}
}

func TestRepositoryGetIdempotencyRecordPropagatesDynamoError(t *testing.T) {
	fake := &fakeDynamoClient{getItemErr: errors.New("dynamo unavailable")}
	repo := NewRepository(fake, "orders-dev")

	if _, err := repo.GetIdempotencyRecord(context.Background(), "customer-1", "order-key-0001"); err == nil {
		t.Fatal("GetIdempotencyRecord() error = nil, want DynamoDB error")
	}
}

func orderQueryItems(t *testing.T, order domain.Order) []map[string]types.AttributeValue {
	t.Helper()

	meta := orderMetaItem{
		PK:            "ORDER#" + order.OrderID,
		SK:            "META",
		EntityType:    "Order",
		OrderID:       order.OrderID,
		CustomerID:    order.CustomerID,
		Status:        string(order.Status),
		TotalCents:    order.TotalCents,
		Currency:      order.Currency,
		PaymentMethod: string(order.PaymentMethod),
		CreatedAt:     order.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     order.UpdatedAt.UTC().Format(time.RFC3339),
	}
	metaAV, err := attributevalue.MarshalMap(meta)
	if err != nil {
		t.Fatalf("marshal meta: %v", err)
	}

	items := []map[string]types.AttributeValue{metaAV}
	for _, item := range order.Items {
		record := orderItemRecord{
			PK:             "ORDER#" + order.OrderID,
			SK:             "ITEM#" + item.SKU,
			EntityType:     "OrderItem",
			SKU:            item.SKU,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			LineTotalCents: item.LineTotalCents,
		}
		av, err := attributevalue.MarshalMap(record)
		if err != nil {
			t.Fatalf("marshal item %s: %v", item.SKU, err)
		}
		items = append(items, av)
	}
	return items
}

func TestRepositoryGetOrderReconstructsOrder(t *testing.T) {
	now := time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)
	order, err := domain.NewOrder("customer-1", []domain.OrderItem{
		{SKU: "SKU-001", Quantity: 2, UnitPriceCents: 1599},
		{SKU: "SKU-002", Quantity: 1, UnitPriceCents: 500},
	}, domain.PaymentMethodCardOK, now)
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}

	fake := &fakeDynamoClient{
		queryOutput: &dynamodb.QueryOutput{Items: orderQueryItems(t, order)},
	}
	repo := NewRepository(fake, "orders-dev")

	got, err := repo.GetOrder(context.Background(), order.OrderID)
	if err != nil {
		t.Fatalf("GetOrder() error = %v", err)
	}
	if fake.queryGot == nil {
		t.Fatal("Query was not called")
	}
	if fake.queryGot.TableName == nil || *fake.queryGot.TableName != "orders-dev" {
		t.Errorf("Query.TableName = %v, want orders-dev", fake.queryGot.TableName)
	}
	if fake.queryGot.KeyConditionExpression == nil || *fake.queryGot.KeyConditionExpression != "PK = :pk" {
		t.Errorf("Query.KeyConditionExpression = %v, want PK = :pk", fake.queryGot.KeyConditionExpression)
	}
	if fake.queryGot.ConsistentRead == nil || !*fake.queryGot.ConsistentRead {
		t.Error("Query.ConsistentRead = false, want true")
	}
	pkValue, ok := fake.queryGot.ExpressionAttributeValues[":pk"].(*types.AttributeValueMemberS)
	if !ok || pkValue.Value != "ORDER#"+order.OrderID {
		t.Errorf("Query :pk = %#v, want ORDER#%s", fake.queryGot.ExpressionAttributeValues[":pk"], order.OrderID)
	}

	if got.OrderID != order.OrderID || got.CustomerID != order.CustomerID {
		t.Errorf("order identity = %q/%q, want %q/%q", got.OrderID, got.CustomerID, order.OrderID, order.CustomerID)
	}
	if got.Status != domain.OrderStatusPending || got.Currency != "USD" || got.PaymentMethod != domain.PaymentMethodCardOK {
		t.Errorf("order status/currency/payment = %q/%q/%q", got.Status, got.Currency, got.PaymentMethod)
	}
	if got.TotalCents != 3698 || len(got.Items) != 2 {
		t.Fatalf("order total/items = %d/%d, want 3698/2", got.TotalCents, len(got.Items))
	}
	if got.Items[0].SKU != "SKU-001" || got.Items[0].Quantity != 2 || got.Items[0].UnitPriceCents != 1599 || got.Items[0].LineTotalCents != 3198 {
		t.Errorf("first item = %+v", got.Items[0])
	}
	if got.Items[1].SKU != "SKU-002" || got.Items[1].LineTotalCents != 500 {
		t.Errorf("second item = %+v", got.Items[1])
	}
	if !got.CreatedAt.Equal(now) || !got.UpdatedAt.Equal(now) {
		t.Errorf("timestamps = %s/%s, want %s", got.CreatedAt, got.UpdatedAt, now)
	}
	if got.CreatedAt.Location() != time.UTC {
		t.Errorf("CreatedAt location = %v, want UTC", got.CreatedAt.Location())
	}
}

func TestRepositoryGetOrderNotFound(t *testing.T) {
	fake := &fakeDynamoClient{queryOutput: &dynamodb.QueryOutput{}}
	repo := NewRepository(fake, "orders-dev")

	_, err := repo.GetOrder(context.Background(), "missing-id")
	if !errors.Is(err, domain.ErrOrderNotFound) {
		t.Fatalf("GetOrder() error = %v, want ErrOrderNotFound", err)
	}
}

func TestRepositoryGetOrderPropagatesQueryError(t *testing.T) {
	fake := &fakeDynamoClient{queryErr: errors.New("dynamo unavailable")}
	repo := NewRepository(fake, "orders-dev")

	if _, err := repo.GetOrder(context.Background(), "any-id"); err == nil {
		t.Fatal("GetOrder() error = nil, want error")
	}
}
