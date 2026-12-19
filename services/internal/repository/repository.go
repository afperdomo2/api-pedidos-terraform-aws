// Package repository encapsula el acceso a DynamoDB single-table.
package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"orders-api/internal/domain"
)

// TransactWriteItemsAPI es la parte del cliente DynamoDB que usa el repositorio.
// Se define como interfaz para poder probar con un fake sin AWS.
type TransactWriteItemsAPI interface {
	TransactWriteItems(ctx context.Context, params *dynamodb.TransactWriteItemsInput, optFns ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error)
}

// Repository es el repositorio de pedidos sobre DynamoDB.
type Repository struct {
	client    TransactWriteItemsAPI
	tableName string
}

// NewRepository crea un repositorio con un cliente DynamoDB inyectado.
func NewRepository(client TransactWriteItemsAPI, tableName string) *Repository {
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

// CreateOrder escribe de forma atómica el pedido (ORDER#<id>/META) y cada item
// (ORDER#<id>/ITEM#<sku>) con TransactWriteItems.
func (r *Repository) CreateOrder(ctx context.Context, order domain.Order) error {
	if len(order.Items) == 0 {
		return fmt.Errorf("order must contain at least one item")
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

	_, err = r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: transactItems,
	})
	if err != nil {
		return fmt.Errorf("transact write order: %w", err)
	}

	return nil
}
