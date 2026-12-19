// Package domain define las entidades y reglas del negocio de pedidos.
package domain

import (
	"crypto/rand"
	"fmt"
	"time"
)

// Moneda única soportada por la API.
const CurrencyUSD = "USD"

// OrderStatus representa el estado de un pedido.
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "PENDING"
	OrderStatusConfirmed OrderStatus = "CONFIRMED"
	OrderStatusCancelled OrderStatus = "CANCELLED"
)

// PaymentMethod representa el método de pago simulado.
type PaymentMethod string

const (
	PaymentMethodCardOK       PaymentMethod = "card_ok"
	PaymentMethodCardDeclined PaymentMethod = "card_declined"
)

// OrderItem es una línea de un pedido.
type OrderItem struct {
	SKU            string `json:"sku"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int64  `json:"unitPriceCents"`
	LineTotalCents int64  `json:"lineTotalCents"`
}

// Order es un pedido de la API. Los timestamps se serializan en RFC3339 UTC.
type Order struct {
	OrderID            string        `json:"orderId"`
	CustomerID         string        `json:"customerId"`
	Status             OrderStatus   `json:"status"`
	Items              []OrderItem   `json:"items"`
	TotalCents         int64         `json:"totalCents"`
	Currency           string        `json:"currency"`
	PaymentMethod      PaymentMethod `json:"paymentMethod"`
	CancellationReason string        `json:"cancellationReason,omitempty"`
	CreatedAt          time.Time     `json:"createdAt"`
	UpdatedAt          time.Time     `json:"updatedAt"`
}

// NewOrder construye un pedido PENDING con IDs UUID v4, timestamps UTC,
// totales por línea y total general calculados a partir de los items.
func NewOrder(customerID string, items []OrderItem, paymentMethod PaymentMethod, now time.Time) (Order, error) {
	orderID, err := NewUUID()
	if err != nil {
		return Order{}, fmt.Errorf("generate order id: %w", err)
	}

	now = now.UTC().Truncate(time.Second)
	orderItems := make([]OrderItem, len(items))
	var totalCents int64

	for i, item := range items {
		lineTotal := int64(item.Quantity) * item.UnitPriceCents
		item.LineTotalCents = lineTotal
		orderItems[i] = item
		totalCents += lineTotal
	}

	return Order{
		OrderID:       orderID,
		CustomerID:    customerID,
		Status:        OrderStatusPending,
		Items:         orderItems,
		TotalCents:    totalCents,
		Currency:      CurrencyUSD,
		PaymentMethod: paymentMethod,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

// NewUUID genera un UUID v4 usando crypto/rand.
func NewUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}

	// Version 4 (bits 0100) y variante RFC 4122 (bits 10xx).
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
