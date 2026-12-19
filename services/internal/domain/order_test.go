package domain

import (
	"regexp"
	"testing"
	"time"
)

func TestNewOrderCalculatesTotalsAndUsesUTC(t *testing.T) {
	now := time.Date(2026, 12, 19, 15, 4, 5, 987654321, time.FixedZone("COT", -5*60*60))

	order, err := NewOrder("customer-1", []OrderItem{
		{SKU: "SKU-001", Quantity: 2, UnitPriceCents: 1599},
		{SKU: "SKU-002", Quantity: 1, UnitPriceCents: 500},
	}, PaymentMethodCardOK, now)
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}

	if order.Status != OrderStatusPending {
		t.Errorf("Status = %q, want %q", order.Status, OrderStatusPending)
	}
	if order.Currency != CurrencyUSD {
		t.Errorf("Currency = %q, want %q", order.Currency, CurrencyUSD)
	}
	if order.Items[0].LineTotalCents != 3198 {
		t.Errorf("Items[0].LineTotalCents = %d, want 3198", order.Items[0].LineTotalCents)
	}
	if order.Items[1].LineTotalCents != 500 {
		t.Errorf("Items[1].LineTotalCents = %d, want 500", order.Items[1].LineTotalCents)
	}
	if order.TotalCents != 3698 {
		t.Errorf("TotalCents = %d, want 3698", order.TotalCents)
	}

	wantTime := now.UTC().Truncate(time.Second)
	if !order.CreatedAt.Equal(wantTime) {
		t.Errorf("CreatedAt = %s, want %s", order.CreatedAt, wantTime)
	}
	if order.CreatedAt.Location() != time.UTC {
		t.Errorf("CreatedAt location = %v, want UTC", order.CreatedAt.Location())
	}
	if !order.UpdatedAt.Equal(wantTime) {
		t.Errorf("UpdatedAt = %s, want %s", order.UpdatedAt, wantTime)
	}

	uuidV4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if !uuidV4.MatchString(order.OrderID) {
		t.Errorf("OrderID = %q, want UUID v4", order.OrderID)
	}
}
