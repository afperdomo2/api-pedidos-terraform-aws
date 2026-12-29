// Package events define los payloads de eventos de dominio publicados por el servicio.
package events

import (
	"time"

	"orders-api/internal/domain"
)

const (
	OrderCreatedType        = "OrderCreated"
	OrderEventSchemaVersion = 1
)

// OrderCreatedDetail es el payload de dominio guardado en el outbox transaccional.
type OrderCreatedDetail struct {
	SchemaVersion int                  `json:"schemaVersion" dynamodbav:"schemaVersion"`
	EventID       string               `json:"eventId" dynamodbav:"eventId"`
	OrderID       string               `json:"orderId" dynamodbav:"orderId"`
	CustomerID    string               `json:"customerId" dynamodbav:"customerId"`
	Status        domain.OrderStatus   `json:"status" dynamodbav:"status"`
	Items         []OrderCreatedItem   `json:"items" dynamodbav:"items"`
	TotalCents    int64                `json:"totalCents" dynamodbav:"totalCents"`
	Currency      string               `json:"currency" dynamodbav:"currency"`
	PaymentMethod domain.PaymentMethod `json:"paymentMethod" dynamodbav:"paymentMethod"`
	OccurredAt    string               `json:"occurredAt" dynamodbav:"occurredAt"`
}

// OrderCreatedItem es un artículo incluido en un evento OrderCreated.
type OrderCreatedItem struct {
	SKU            string `json:"sku" dynamodbav:"sku"`
	Quantity       int    `json:"quantity" dynamodbav:"quantity"`
	UnitPriceCents int64  `json:"unitPriceCents" dynamodbav:"unitPriceCents"`
	LineTotalCents int64  `json:"lineTotalCents" dynamodbav:"lineTotalCents"`
}

// NewOrderCreatedDetail construye el payload versionado a partir de un pedido persistido.
func NewOrderCreatedDetail(order domain.Order, eventID string) OrderCreatedDetail {
	items := make([]OrderCreatedItem, len(order.Items))
	for i, item := range order.Items {
		items[i] = OrderCreatedItem{
			SKU:            item.SKU,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			LineTotalCents: item.LineTotalCents,
		}
	}

	return OrderCreatedDetail{
		SchemaVersion: OrderEventSchemaVersion,
		EventID:       eventID,
		OrderID:       order.OrderID,
		CustomerID:    order.CustomerID,
		Status:        order.Status,
		Items:         items,
		TotalCents:    order.TotalCents,
		Currency:      order.Currency,
		PaymentMethod: order.PaymentMethod,
		OccurredAt:    order.CreatedAt.UTC().Format(time.RFC3339),
	}
}
