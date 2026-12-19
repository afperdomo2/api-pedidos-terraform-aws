package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"orders-api/internal/domain"
)

type fakeDynamoClient struct {
	got *dynamodb.TransactWriteItemsInput
	err error
}

func (f *fakeDynamoClient) TransactWriteItems(_ context.Context, params *dynamodb.TransactWriteItemsInput, _ ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error) {
	f.got = params
	if f.err != nil {
		return nil, f.err
	}
	return &dynamodb.TransactWriteItemsOutput{}, nil
}

func TestRepositoryCreateOrderWritesMetaAndItemsAtomically(t *testing.T) {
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

	if err := repo.CreateOrder(context.Background(), order); err != nil {
		t.Fatalf("CreateOrder() error = %v", err)
	}
	if fake.got == nil {
		t.Fatal("TransactWriteItems was not called")
	}
	if len(fake.got.TransactItems) != 3 {
		t.Fatalf("len(TransactItems) = %d, want 3", len(fake.got.TransactItems))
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

	if err := repo.CreateOrder(context.Background(), order); err == nil {
		t.Fatal("CreateOrder() error = nil, want error")
	}
}

func TestRepositoryCreateOrderRejectsEmptyItems(t *testing.T) {
	repo := NewRepository(&fakeDynamoClient{}, "orders-dev")

	err := repo.CreateOrder(context.Background(), domain.Order{OrderID: "order-1"})
	if err == nil {
		t.Fatal("CreateOrder() error = nil, want error")
	}
}
