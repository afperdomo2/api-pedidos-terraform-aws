// Package repository encapsula el acceso a DynamoDB single-table.
package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"orders-api/internal/domain"
	"orders-api/internal/events"
	"orders-api/internal/idempotency"
	"orders-api/internal/outbox"
)

const outboxTTL = 7 * 24 * time.Hour

// TransactWriteItemsAPI es la parte del cliente DynamoDB que usa el repositorio
// para crear pedidos. Se define como interfaz para poder probar con un fake.
type TransactWriteItemsAPI interface {
	TransactWriteItems(ctx context.Context, params *dynamodb.TransactWriteItemsInput, optFns ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error)
}

// QueryAPI es la parte del cliente DynamoDB que usa el repositorio para consultar.
type QueryAPI interface {
	Query(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error)
}

// GetItemAPI es la parte del cliente DynamoDB que usa el repositorio para leer.
type GetItemAPI interface {
	GetItem(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
}

// DynamoDBAPI agrupa las operaciones de DynamoDB usadas por el repositorio.
type DynamoDBAPI interface {
	TransactWriteItemsAPI
	QueryAPI
	GetItemAPI
}

// Repository es el repositorio de pedidos sobre DynamoDB.
type Repository struct {
	client    DynamoDBAPI
	tableName string
}

// NewRepository crea un repositorio con un cliente DynamoDB inyectado.
func NewRepository(client DynamoDBAPI, tableName string) *Repository {
	return &Repository{client: client, tableName: tableName}
}

// NewDynamoDBRepository carga la configuración de AWS y crea el cliente DynamoDB.
func NewDynamoDBRepository(ctx context.Context, tableName string) (*Repository, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	return NewRepository(dynamodb.NewFromConfig(cfg), tableName), nil
}

type orderMetaItem struct {
	PK            string `dynamodbav:"PK"`
	SK            string `dynamodbav:"SK"`
	EntityType    string `dynamodbav:"entityType"`
	OrderID       string `dynamodbav:"orderId"`
	CustomerID    string `dynamodbav:"customerId"`
	Status        string `dynamodbav:"status"`
	TotalCents    int64  `dynamodbav:"totalCents"`
	Currency      string `dynamodbav:"currency"`
	PaymentMethod string `dynamodbav:"paymentMethod"`
	CreatedAt     string `dynamodbav:"createdAt"`
	UpdatedAt     string `dynamodbav:"updatedAt"`
}

type orderItemRecord struct {
	PK             string `dynamodbav:"PK"`
	SK             string `dynamodbav:"SK"`
	EntityType     string `dynamodbav:"entityType"`
	SKU            string `dynamodbav:"sku"`
	Quantity       int    `dynamodbav:"quantity"`
	UnitPriceCents int64  `dynamodbav:"unitPriceCents"`
	LineTotalCents int64  `dynamodbav:"lineTotalCents"`
}

type idempotencyItemRecord struct {
	PK             string `dynamodbav:"PK"`
	SK             string `dynamodbav:"SK"`
	EntityType     string `dynamodbav:"entityType"`
	CustomerID     string `dynamodbav:"customerId"`
	IdempotencyKey string `dynamodbav:"idempotencyKey"`
	RequestHash    string `dynamodbav:"requestHash"`
	ResponseStatus int    `dynamodbav:"responseStatus"`
	ResponseBody   string `dynamodbav:"responseBody"`
	CreatedAt      string `dynamodbav:"createdAt"`
	ExpiresAt      int64  `dynamodbav:"expiresAt"`
}

type outboxItemRecord struct {
	PK          string                    `dynamodbav:"PK"`
	SK          string                    `dynamodbav:"SK"`
	EntityType  string                    `dynamodbav:"entityType"`
	EventID     string                    `dynamodbav:"eventId"`
	EventType   string                    `dynamodbav:"eventType"`
	AggregateID string                    `dynamodbav:"aggregateId"`
	Detail      events.OrderCreatedDetail `dynamodbav:"detail"`
	Status      outbox.OutboxStatus       `dynamodbav:"status"`
	CreatedAt   string                    `dynamodbav:"createdAt"`
	ExpiresAt   int64                     `dynamodbav:"expiresAt"`
}

// CreateOrder escribe atómicamente el pedido, sus artículos, el registro de idempotencia y el evento outbox.
func (r *Repository) CreateOrder(ctx context.Context, order domain.Order, idempotencyRecord idempotency.Record) error {
	if len(order.Items) == 0 {
		return fmt.Errorf("order must contain at least one item")
	}
	if idempotencyRecord.CustomerID != order.CustomerID {
		return fmt.Errorf("idempotency record customerId does not match order")
	}

	tableName := aws.String(r.tableName)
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
		return fmt.Errorf("marshal order meta: %w", err)
	}

	transactItems := make([]types.TransactWriteItem, 0, 1+len(order.Items))
	transactItems = append(transactItems, types.TransactWriteItem{
		Put: &types.Put{TableName: tableName, Item: metaAV},
	})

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

		itemAV, err := attributevalue.MarshalMap(record)
		if err != nil {
			return fmt.Errorf("marshal order item %s: %w", item.SKU, err)
		}

		transactItems = append(transactItems, types.TransactWriteItem{
			Put: &types.Put{TableName: tableName, Item: itemAV},
		})
	}

	idempotencyRecordItem := idempotencyItemRecord{
		PK:             "IDEMPOTENCY#" + idempotencyRecord.CustomerID + "#" + idempotencyRecord.Key,
		SK:             "META",
		EntityType:     "Idempotency",
		CustomerID:     idempotencyRecord.CustomerID,
		IdempotencyKey: idempotencyRecord.Key,
		RequestHash:    idempotencyRecord.RequestHash,
		ResponseStatus: idempotencyRecord.ResponseStatus,
		ResponseBody:   idempotencyRecord.ResponseBody,
		CreatedAt:      idempotencyRecord.CreatedAt,
		ExpiresAt:      idempotencyRecord.ExpiresAt,
	}
	idempotencyAV, err := attributevalue.MarshalMap(idempotencyRecordItem)
	if err != nil {
		return fmt.Errorf("marshal idempotency record: %w", err)
	}
	idempotencyItemIndex := len(transactItems)
	transactItems = append(transactItems, types.TransactWriteItem{
		Put: &types.Put{
			TableName:           tableName,
			Item:                idempotencyAV,
			ConditionExpression: aws.String("attribute_not_exists(PK) OR expiresAt < :now"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":now": &types.AttributeValueMemberN{Value: strconv.FormatInt(time.Now().UTC().Unix(), 10)},
			},
		},
	})

	eventID, err := domain.NewUUID()
	if err != nil {
		return fmt.Errorf("generate outbox event id: %w", err)
	}
	outboxRecord := outboxItemRecord{
		PK:          "OUTBOX#" + eventID,
		SK:          "META",
		EntityType:  "OutboxEvent",
		EventID:     eventID,
		EventType:   events.OrderCreatedType,
		AggregateID: order.OrderID,
		Detail:      events.NewOrderCreatedDetail(order, eventID),
		Status:      outbox.OutboxStatusPending,
		CreatedAt:   order.CreatedAt.UTC().Format(time.RFC3339),
		ExpiresAt:   order.CreatedAt.UTC().Add(outboxTTL).Unix(),
	}
	outboxAV, err := attributevalue.MarshalMap(outboxRecord)
	if err != nil {
		return fmt.Errorf("marshal outbox event: %w", err)
	}
	transactItems = append(transactItems, types.TransactWriteItem{
		Put: &types.Put{TableName: tableName, Item: outboxAV},
	})

	_, err = r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: transactItems,
	})
	if err != nil {
		if isIdempotencyConditionFailure(err, idempotencyItemIndex) {
			return fmt.Errorf("create order: %w", domain.ErrIdempotencyKeyAlreadyUsed)
		}
		return fmt.Errorf("transact write order: %w", err)
	}

	return nil
}

func isIdempotencyConditionFailure(err error, itemIndex int) bool {
	var transactionCanceled *types.TransactionCanceledException
	if errors.As(err, &transactionCanceled) {
		if itemIndex >= len(transactionCanceled.CancellationReasons) {
			return false
		}
		return aws.ToString(transactionCanceled.CancellationReasons[itemIndex].Code) == "ConditionalCheckFailed"
	}

	var conditionalCheckFailed *types.ConditionalCheckFailedException
	return errors.As(err, &conditionalCheckFailed)
}

// GetIdempotencyRecord lee el resultado original asociado a un cliente y una clave.
func (r *Repository) GetIdempotencyRecord(ctx context.Context, customerID, key string) (idempotency.Record, error) {
	output, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "IDEMPOTENCY#" + customerID + "#" + key},
			"SK": &types.AttributeValueMemberS{Value: "META"},
		},
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return idempotency.Record{}, fmt.Errorf("get idempotency record: %w", err)
	}
	if len(output.Item) == 0 {
		return idempotency.Record{}, domain.ErrIdempotencyRecordNotFound
	}

	var item idempotencyItemRecord
	if err := attributevalue.UnmarshalMap(output.Item, &item); err != nil {
		return idempotency.Record{}, fmt.Errorf("unmarshal idempotency record: %w", err)
	}
	if item.EntityType != "Idempotency" || item.CustomerID != customerID || item.IdempotencyKey != key {
		return idempotency.Record{}, fmt.Errorf("idempotency record identity does not match lookup key")
	}

	return idempotency.Record{
		CustomerID:     item.CustomerID,
		Key:            item.IdempotencyKey,
		RequestHash:    item.RequestHash,
		ResponseStatus: item.ResponseStatus,
		ResponseBody:   item.ResponseBody,
		CreatedAt:      item.CreatedAt,
		ExpiresAt:      item.ExpiresAt,
	}, nil
}

// GetOrder consulta por PK ORDER#<orderId> y reconstruye el pedido con sus
// items. Devuelve domain.ErrOrderNotFound si no existe el registro META.
func (r *Repository) GetOrder(ctx context.Context, orderID string) (domain.Order, error) {
	output, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: "ORDER#" + orderID},
		},
		// Lectura consistente para que un GET inmediatamente posterior a POST vea el pedido.
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return domain.Order{}, fmt.Errorf("query order: %w", err)
	}

	var meta *orderMetaItem
	items := make([]domain.OrderItem, 0)

	for _, raw := range output.Items {
		var header struct {
			EntityType string `dynamodbav:"entityType"`
		}
		if err := attributevalue.UnmarshalMap(raw, &header); err != nil {
			return domain.Order{}, fmt.Errorf("unmarshal order entity type: %w", err)
		}

		switch header.EntityType {
		case "Order":
			var record orderMetaItem
			if err := attributevalue.UnmarshalMap(raw, &record); err != nil {
				return domain.Order{}, fmt.Errorf("unmarshal order meta: %w", err)
			}
			meta = &record

		case "OrderItem":
			var record orderItemRecord
			if err := attributevalue.UnmarshalMap(raw, &record); err != nil {
				return domain.Order{}, fmt.Errorf("unmarshal order item: %w", err)
			}
			items = append(items, domain.OrderItem{
				SKU:            record.SKU,
				Quantity:       record.Quantity,
				UnitPriceCents: record.UnitPriceCents,
				LineTotalCents: record.LineTotalCents,
			})
		}
	}

	if meta == nil {
		return domain.Order{}, domain.ErrOrderNotFound
	}

	createdAt, err := time.Parse(time.RFC3339, meta.CreatedAt)
	if err != nil {
		return domain.Order{}, fmt.Errorf("parse createdAt: %w", err)
	}
	updatedAt, err := time.Parse(time.RFC3339, meta.UpdatedAt)
	if err != nil {
		return domain.Order{}, fmt.Errorf("parse updatedAt: %w", err)
	}

	return domain.Order{
		OrderID:       meta.OrderID,
		CustomerID:    meta.CustomerID,
		Status:        domain.OrderStatus(meta.Status),
		Items:         items,
		TotalCents:    meta.TotalCents,
		Currency:      meta.Currency,
		PaymentMethod: domain.PaymentMethod(meta.PaymentMethod),
		CreatedAt:     createdAt.UTC(),
		UpdatedAt:     updatedAt.UTC(),
	}, nil
}
