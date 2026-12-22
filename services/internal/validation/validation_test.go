package validation

import (
	"fmt"
	"strings"
	"testing"
)

func validCreateOrderRequest() CreateOrderRequest {
	return CreateOrderRequest{
		CustomerID: "customer-1",
		Items: []ItemInput{
			{SKU: "SKU-001", Quantity: 2, UnitPriceCents: 1599},
		},
		PaymentMethod: PaymentMethodCardOK,
	}
}

func hasFieldError(errs []FieldError, field string) bool {
	for _, err := range errs {
		if err.Field == field {
			return true
		}
	}
	return false
}

func TestIsValidIdempotencyKey(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want bool
	}{
		{name: "minimum length", key: "a1b2c3d4", want: true},
		{name: "maximum length", key: strings.Repeat("a", 128), want: true},
		{name: "too short", key: "a1b2c3d", want: false},
		{name: "too long", key: strings.Repeat("a", 129), want: false},
		{name: "allowed separators", key: "abc_DEF-123", want: true},
		{name: "spaces are rejected", key: "abc def8", want: false},
		{name: "unsupported punctuation is rejected", key: "abc.def-123", want: false},
		{name: "empty", key: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidIdempotencyKey(tt.key); got != tt.want {
				t.Errorf("IsValidIdempotencyKey(%q) = %t, want %t", tt.key, got, tt.want)
			}
		})
	}
}

func TestValidateCreateOrderValid(t *testing.T) {
	if errs := ValidateCreateOrder(validCreateOrderRequest()); len(errs) != 0 {
		t.Fatalf("ValidateCreateOrder() = %+v, want no errors", errs)
	}
}

func TestValidateCreateOrderInvalidCases(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(*CreateOrderRequest)
		wantField string
	}{
		{
			name:      "customerId required",
			mutate:    func(r *CreateOrderRequest) { r.CustomerID = "   " },
			wantField: "customerId",
		},
		{
			name:      "no items",
			mutate:    func(r *CreateOrderRequest) { r.Items = nil },
			wantField: "items",
		},
		{
			name: "too many items",
			mutate: func(r *CreateOrderRequest) {
				r.Items = make([]ItemInput, 0, MaxItems+1)
				for i := 0; i <= MaxItems; i++ {
					r.Items = append(r.Items, ItemInput{
						SKU:            fmt.Sprintf("SKU-%03d", i),
						Quantity:       1,
						UnitPriceCents: 100,
					})
				}
			},
			wantField: "items",
		},
		{
			name:      "invalid sku",
			mutate:    func(r *CreateOrderRequest) { r.Items[0].SKU = "bad-sku" },
			wantField: "items[0].sku",
		},
		{
			name: "duplicate sku",
			mutate: func(r *CreateOrderRequest) {
				r.Items = append(r.Items, ItemInput{SKU: "SKU-001", Quantity: 1, UnitPriceCents: 100})
			},
			wantField: "items[1].sku",
		},
		{
			name:      "quantity too low",
			mutate:    func(r *CreateOrderRequest) { r.Items[0].Quantity = 0 },
			wantField: "items[0].quantity",
		},
		{
			name:      "quantity too high",
			mutate:    func(r *CreateOrderRequest) { r.Items[0].Quantity = MaxQuantity + 1 },
			wantField: "items[0].quantity",
		},
		{
			name:      "unit price too low",
			mutate:    func(r *CreateOrderRequest) { r.Items[0].UnitPriceCents = 0 },
			wantField: "items[0].unitPriceCents",
		},
		{
			name:      "unit price too high",
			mutate:    func(r *CreateOrderRequest) { r.Items[0].UnitPriceCents = MaxUnitPriceCents + 1 },
			wantField: "items[0].unitPriceCents",
		},
		{
			name:      "invalid payment method",
			mutate:    func(r *CreateOrderRequest) { r.PaymentMethod = "cash" },
			wantField: "paymentMethod",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validCreateOrderRequest()
			tt.mutate(&req)

			errs := ValidateCreateOrder(req)
			if !hasFieldError(errs, tt.wantField) {
				t.Fatalf("ValidateCreateOrder() = %+v, want error on field %q", errs, tt.wantField)
			}
		})
	}
}
