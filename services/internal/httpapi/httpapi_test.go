package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"orders-api/internal/domain"
	"orders-api/internal/validation"
)

type fakeStore struct {
	calls   int
	created domain.Order
	err     error
}

func (f *fakeStore) CreateOrder(_ context.Context, order domain.Order) error {
	f.calls++
	f.created = order
	return f.err
}

func newTestHandler(store OrderStore) *Handler {
	h := NewHandler(store)
	h.now = func() time.Time { return time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC) }
	return h
}

func postOrdersRequest(body string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		RawPath: "/orders",
		Body:    body,
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			RequestID: "req-123",
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: http.MethodPost,
				Path:   "/orders",
			},
		},
	}
}

func TestHandleCreateOrderSuccess(t *testing.T) {
	store := &fakeStore{}
	h := newTestHandler(store)

	body := `{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":2,"unitPriceCents":1599}],"paymentMethod":"card_ok"}`
	resp, err := h.Handle(context.Background(), postOrdersRequest(body))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("StatusCode = %d, want 201; body=%s", resp.StatusCode, resp.Body)
	}
	if store.calls != 1 {
		t.Fatalf("store.calls = %d, want 1", store.calls)
	}
	if store.created.CustomerID != "dev-customer-1" || store.created.TotalCents != 3198 {
		t.Errorf("created order = %+v", store.created)
	}

	var got domain.Order
	if err := json.Unmarshal([]byte(resp.Body), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got.OrderID == "" {
		t.Error("response orderId is empty")
	}
	if got.Status != domain.OrderStatusPending {
		t.Errorf("response status = %q, want PENDING", got.Status)
	}
	if got.TotalCents != 3198 || got.Items[0].LineTotalCents != 3198 {
		t.Errorf("response totals = %+v", got)
	}
	if resp.Headers["Content-Type"] != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", resp.Headers["Content-Type"])
	}
}

func TestHandleCreateOrderValidationError(t *testing.T) {
	store := &fakeStore{}
	h := newTestHandler(store)

	body := `{"customerId":"dev-customer-1","items":[],"paymentMethod":"card_ok"}`
	resp, err := h.Handle(context.Background(), postOrdersRequest(body))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("StatusCode = %d, want 400", resp.StatusCode)
	}
	if store.calls != 0 {
		t.Fatalf("store.calls = %d, want 0", store.calls)
	}

	var payload struct {
		Error struct {
			Code    string                  `json:"code"`
			Details []validation.FieldError `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &payload); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}
	if payload.Error.Code != "VALIDATION_ERROR" {
		t.Errorf("error.code = %q, want VALIDATION_ERROR", payload.Error.Code)
	}
	if len(payload.Error.Details) == 0 {
		t.Error("error.details is empty")
	}
}

func TestHandleCreateOrderUnknownField(t *testing.T) {
	store := &fakeStore{}
	h := newTestHandler(store)

	body := `{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":100}],"paymentMethod":"card_ok","extra":true}`
	resp, err := h.Handle(context.Background(), postOrdersRequest(body))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("StatusCode = %d, want 400", resp.StatusCode)
	}
	if store.calls != 0 {
		t.Fatalf("store.calls = %d, want 0", store.calls)
	}
}

func TestHandleCreateOrderStoreError(t *testing.T) {
	store := &fakeStore{err: errors.New("dynamo error")}
	h := newTestHandler(store)

	body := `{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":100}],"paymentMethod":"card_ok"}`
	resp, err := h.Handle(context.Background(), postOrdersRequest(body))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("StatusCode = %d, want 500", resp.StatusCode)
	}
	if store.calls != 1 {
		t.Fatalf("store.calls = %d, want 1", store.calls)
	}
}

func TestHandleUnknownRoute(t *testing.T) {
	h := newTestHandler(&fakeStore{})
	req := events.APIGatewayV2HTTPRequest{
		RawPath: "/orders/123",
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			RequestID: "req-404",
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: http.MethodGet,
				Path:   "/orders/123",
			},
		},
	}

	resp, err := h.Handle(context.Background(), req)
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("StatusCode = %d, want 404", resp.StatusCode)
	}
}
