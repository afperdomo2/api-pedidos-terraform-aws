package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"orders-api/internal/domain"
	"orders-api/internal/idempotency"
	"orders-api/internal/logging"
	"orders-api/internal/validation"
)

type fakeStore struct {
	calls                   int
	created                 domain.Order
	idempotencyRecord       idempotency.Record
	err                     error
	getIdempotencyCalls     int
	storedIdempotencyRecord idempotency.Record
	getIdempotencyErr       error
	getCalls                int
	getOrder                domain.Order
	getErr                  error
}

func (f *fakeStore) CreateOrder(_ context.Context, order domain.Order, idempotencyRecord idempotency.Record) error {
	f.calls++
	f.created = order
	f.idempotencyRecord = idempotencyRecord
	return f.err
}

func (f *fakeStore) GetIdempotencyRecord(_ context.Context, _, _ string) (idempotency.Record, error) {
	f.getIdempotencyCalls++
	return f.storedIdempotencyRecord, f.getIdempotencyErr
}

func (f *fakeStore) GetOrder(_ context.Context, _ string) (domain.Order, error) {
	f.getCalls++
	return f.getOrder, f.getErr
}

func newTestHandler(store OrderStore) *Handler {
	h := NewHandler(store, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	h.now = func() time.Time { return time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC) }
	return h
}

func postOrdersRequest(body string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		RouteKey: "POST /orders",
		RawPath:  "/orders",
		Body:     body,
		Headers:  map[string]string{"idempotency-key": "valid_key-123"},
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
	if store.idempotencyRecord.CustomerID != store.created.CustomerID ||
		store.idempotencyRecord.Key != "valid_key-123" ||
		len(store.idempotencyRecord.RequestHash) != 64 {
		t.Errorf("idempotency record identity/hash = %+v", store.idempotencyRecord)
	}
	if store.idempotencyRecord.ResponseStatus != http.StatusCreated {
		t.Errorf("idempotency responseStatus = %d, want %d", store.idempotencyRecord.ResponseStatus, http.StatusCreated)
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
	if store.idempotencyRecord.ResponseBody != resp.Body {
		t.Errorf("stored responseBody = %q, want API response %q", store.idempotencyRecord.ResponseBody, resp.Body)
	}
	if resp.Headers["Content-Type"] != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", resp.Headers["Content-Type"])
	}
	if resp.Headers["Idempotency-Replayed"] != "false" {
		t.Errorf("Idempotency-Replayed = %q, want false", resp.Headers["Idempotency-Replayed"])
	}
}

func TestHandleCreateOrderReplayReturnsStoredResponse(t *testing.T) {
	body := `{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":2,"unitPriceCents":1599}],"paymentMethod":"card_ok"}`
	var input validation.CreateOrderRequest
	if err := json.Unmarshal([]byte(body), &input); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	requestHash, err := idempotency.HashRequest(input)
	if err != nil {
		t.Fatalf("HashRequest() error = %v", err)
	}

	storedOrder, err := domain.NewOrder("dev-customer-1", []domain.OrderItem{
		{SKU: "SKU-001", Quantity: 2, UnitPriceCents: 1599},
	}, domain.PaymentMethodCardOK, time.Date(2026, 12, 19, 19, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}
	storedBody, err := json.Marshal(storedOrder)
	if err != nil {
		t.Fatalf("marshal stored order: %v", err)
	}

	store := &fakeStore{
		err: domain.ErrIdempotencyKeyAlreadyUsed,
		storedIdempotencyRecord: idempotency.Record{
			CustomerID:     "dev-customer-1",
			Key:            "valid_key-123",
			RequestHash:    requestHash,
			ResponseStatus: http.StatusCreated,
			ResponseBody:   string(storedBody),
		},
	}
	h := newTestHandler(store)

	resp, err := h.Handle(context.Background(), postOrdersRequest(body))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("StatusCode = %d, want 201; body=%s", resp.StatusCode, resp.Body)
	}
	if resp.Body != string(storedBody) {
		t.Errorf("response body = %q, want stored body %q", resp.Body, storedBody)
	}
	if resp.Headers["Idempotency-Replayed"] != "true" {
		t.Errorf("Idempotency-Replayed = %q, want true", resp.Headers["Idempotency-Replayed"])
	}
	if store.calls != 1 || store.getIdempotencyCalls != 1 {
		t.Errorf("CreateOrder/GetIdempotencyRecord calls = %d/%d, want 1/1", store.calls, store.getIdempotencyCalls)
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

func TestHandleCreateOrderRequiresIdempotencyKey(t *testing.T) {
	store := &fakeStore{}
	h := newTestHandler(store)
	req := postOrdersRequest(`{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":100}],"paymentMethod":"card_ok"}`)
	req.Headers = nil

	resp, err := h.Handle(context.Background(), req)
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("StatusCode = %d, want 400; body=%s", resp.StatusCode, resp.Body)
	}
	if store.calls != 0 {
		t.Fatalf("store.calls = %d, want 0", store.calls)
	}

	var payload struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &payload); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}
	if payload.Error.Code != "IDEMPOTENCY_KEY_REQUIRED" {
		t.Errorf("error.code = %q, want IDEMPOTENCY_KEY_REQUIRED", payload.Error.Code)
	}
}

func TestHandleCreateOrderRejectsInvalidIdempotencyKey(t *testing.T) {
	store := &fakeStore{}
	h := newTestHandler(store)
	req := postOrdersRequest(`{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":100}],"paymentMethod":"card_ok"}`)
	req.Headers = map[string]string{"Idempotency-Key": "not valid"}

	resp, err := h.Handle(context.Background(), req)
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("StatusCode = %d, want 400; body=%s", resp.StatusCode, resp.Body)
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
	if len(payload.Error.Details) != 1 || payload.Error.Details[0].Field != "Idempotency-Key" {
		t.Errorf("error.details = %+v, want one Idempotency-Key detail", payload.Error.Details)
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

func TestHandleCreateOrderRejectsMalformedJSONAndTrailingData(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "malformed JSON", body: `{"customerId":`},
		{
			name: "multiple JSON values",
			body: `{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":100}],"paymentMethod":"card_ok"} {}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{}
			h := newTestHandler(store)

			resp, err := h.Handle(context.Background(), postOrdersRequest(tt.body))
			if err != nil {
				t.Fatalf("Handle() error = %v", err)
			}
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("StatusCode = %d, want 400; body=%s", resp.StatusCode, resp.Body)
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
			if len(payload.Error.Details) != 1 || payload.Error.Details[0].Field != "body" {
				t.Errorf("error.details = %+v, want one body detail", payload.Error.Details)
			}
		})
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

func TestHandleCreateOrderReplayReadErrorReturnsInternalError(t *testing.T) {
	store := &fakeStore{
		err:               domain.ErrIdempotencyKeyAlreadyUsed,
		getIdempotencyErr: errors.New("dynamo unavailable"),
	}
	h := newTestHandler(store)

	resp, err := h.Handle(context.Background(), postOrdersRequest(`{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":100}],"paymentMethod":"card_ok"}`))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("StatusCode = %d, want 500", resp.StatusCode)
	}
	if store.getIdempotencyCalls != 1 {
		t.Fatalf("GetIdempotencyRecord calls = %d, want 1", store.getIdempotencyCalls)
	}
	if resp.Headers["Idempotency-Replayed"] != "" {
		t.Errorf("Idempotency-Replayed = %q, want no replay header", resp.Headers["Idempotency-Replayed"])
	}
}

func TestHandleCreateOrderDifferentHashReturnsConflict(t *testing.T) {
	store := &fakeStore{
		err: domain.ErrIdempotencyKeyAlreadyUsed,
		storedIdempotencyRecord: idempotency.Record{
			CustomerID:     "dev-customer-1",
			Key:            "valid_key-123",
			RequestHash:    "different-hash",
			ResponseStatus: http.StatusCreated,
			ResponseBody:   `{"orderId":"stored-order"}`,
		},
	}
	h := newTestHandler(store)

	resp, err := h.Handle(context.Background(), postOrdersRequest(`{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":100}],"paymentMethod":"card_ok"}`))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("StatusCode = %d, want 409", resp.StatusCode)
	}
	if resp.Headers["Idempotency-Replayed"] != "" {
		t.Errorf("Idempotency-Replayed = %q, want no replay header", resp.Headers["Idempotency-Replayed"])
	}

	var payload struct {
		Error struct {
			Code      string `json:"code"`
			Message   string `json:"message"`
			RequestID string `json:"requestId"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &payload); err != nil {
		t.Fatalf("unmarshal conflict response: %v", err)
	}
	if payload.Error.Code != "IDEMPOTENCY_CONFLICT" {
		t.Errorf("error.code = %q, want IDEMPOTENCY_CONFLICT", payload.Error.Code)
	}
	if payload.Error.Message != "Idempotency-Key was already used with a different request payload" {
		t.Errorf("error.message = %q", payload.Error.Message)
	}
	if payload.Error.RequestID != "req-123" {
		t.Errorf("error.requestId = %q, want req-123", payload.Error.RequestID)
	}
	if store.calls != 1 || store.getIdempotencyCalls != 1 {
		t.Errorf("CreateOrder/GetIdempotencyRecord calls = %d/%d, want 1/1", store.calls, store.getIdempotencyCalls)
	}
}

func getOrderRequest(orderID string, withPathParameter bool) events.APIGatewayV2HTTPRequest {
	req := events.APIGatewayV2HTTPRequest{
		RouteKey: "GET /orders/{orderId}",
		RawPath:  "/orders/" + orderID,
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			RequestID: "req-get-123",
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: http.MethodGet,
				Path:   "/orders/" + orderID,
			},
		},
	}
	if withPathParameter {
		req.PathParameters = map[string]string{"orderId": orderID}
	}
	return req
}

func TestHandleCreateOrderUsesRouteKeyWithStageInRawPath(t *testing.T) {
	store := &fakeStore{}
	h := newTestHandler(store)
	req := postOrdersRequest(`{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":100}],"paymentMethod":"card_ok"}`)
	req.RawPath = "/dev/orders"

	resp, err := h.Handle(context.Background(), req)
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("StatusCode = %d, want 201; body=%s", resp.StatusCode, resp.Body)
	}
	if store.calls != 1 {
		t.Fatalf("store.calls = %d, want 1", store.calls)
	}
}

func TestHandleGetOrderSuccess(t *testing.T) {
	now := time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)
	order, err := domain.NewOrder("dev-customer-1", []domain.OrderItem{
		{SKU: "SKU-001", Quantity: 2, UnitPriceCents: 1599},
	}, domain.PaymentMethodCardOK, now)
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}

	store := &fakeStore{getOrder: order}
	h := newTestHandler(store)

	resp, err := h.Handle(context.Background(), getOrderRequest(order.OrderID, true))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, want 200; body=%s", resp.StatusCode, resp.Body)
	}
	if store.getCalls != 1 {
		t.Fatalf("store.getCalls = %d, want 1", store.getCalls)
	}

	var got domain.Order
	if err := json.Unmarshal([]byte(resp.Body), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got.OrderID != order.OrderID || got.Status != domain.OrderStatusPending {
		t.Errorf("response order = %+v", got)
	}
	if got.TotalCents != 3198 || len(got.Items) != 1 || got.Items[0].LineTotalCents != 3198 {
		t.Errorf("response totals/items = %+v", got)
	}
}

func TestHandleGetOrderFallsBackToRawPath(t *testing.T) {
	now := time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)
	order, err := domain.NewOrder("dev-customer-1", []domain.OrderItem{
		{SKU: "SKU-001", Quantity: 1, UnitPriceCents: 100},
	}, domain.PaymentMethodCardOK, now)
	if err != nil {
		t.Fatalf("NewOrder() error = %v", err)
	}

	store := &fakeStore{getOrder: order}
	h := newTestHandler(store)

	resp, err := h.Handle(context.Background(), getOrderRequest(order.OrderID, false))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK || store.getCalls != 1 {
		t.Fatalf("StatusCode/getCalls = %d/%d, want 200/1", resp.StatusCode, store.getCalls)
	}
}

func TestHandleGetOrderNotFound(t *testing.T) {
	store := &fakeStore{getErr: domain.ErrOrderNotFound}
	h := newTestHandler(store)

	resp, err := h.Handle(context.Background(), getOrderRequest("missing-order", true))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("StatusCode = %d, want 404; body=%s", resp.StatusCode, resp.Body)
	}

	var payload struct {
		Error struct {
			Code      string `json:"code"`
			RequestID string `json:"requestId"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &payload); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}
	if payload.Error.Code != "ORDER_NOT_FOUND" {
		t.Errorf("error.code = %q, want ORDER_NOT_FOUND", payload.Error.Code)
	}
	if payload.Error.RequestID != "req-get-123" {
		t.Errorf("error.requestId = %q, want req-get-123", payload.Error.RequestID)
	}
}

func TestHandleGetOrderStoreError(t *testing.T) {
	store := &fakeStore{getErr: errors.New("dynamo unavailable")}
	h := newTestHandler(store)

	resp, err := h.Handle(context.Background(), getOrderRequest("order-1", true))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("StatusCode = %d, want 500; body=%s", resp.StatusCode, resp.Body)
	}
}

func TestHandleCreateOrderLogsJSONWithoutPII(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.NewWithWriter(&buf, "orders-api", "dev")
	store := &fakeStore{}
	h := NewHandler(store, logger)
	h.now = func() time.Time { return time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC) }

	body := `{"customerId":"sensitive-customer","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":100}],"paymentMethod":"card_ok"}`
	resp, err := h.Handle(context.Background(), postOrdersRequest(body))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("StatusCode = %d, want 201", resp.StatusCode)
	}

	logLine := strings.TrimSpace(buf.String())
	if strings.Contains(logLine, "sensitive-customer") {
		t.Fatalf("log contains customerId value: %s", logLine)
	}
	if strings.Contains(logLine, `"body"`) || strings.Contains(logLine, "SKU-001") {
		t.Fatalf("log contains request body data: %s", logLine)
	}

	var record map[string]any
	if err := json.Unmarshal([]byte(logLine), &record); err != nil {
		t.Fatalf("log is not valid JSON: %v; line=%s", err, logLine)
	}
	for _, key := range []string{
		"timestamp", "level", "message", "service", "environment",
		"route", "method", "statusCode", "outcome", "durationMs", "requestId", "orderId",
	} {
		if _, ok := record[key]; !ok {
			t.Errorf("log missing key %q: %s", key, logLine)
		}
	}
	if record["service"] != "orders-api" || record["environment"] != "dev" {
		t.Errorf("log service/environment = %v/%v", record["service"], record["environment"])
	}
	if record["route"] != "POST /orders" || record["method"] != "POST" {
		t.Errorf("log route/method = %v/%v", record["route"], record["method"])
	}
	if record["statusCode"] != float64(http.StatusCreated) || record["outcome"] != "created" {
		t.Errorf("log statusCode/outcome = %v/%v", record["statusCode"], record["outcome"])
	}
	if record["requestId"] != "req-123" || record["orderId"] != store.created.OrderID {
		t.Errorf("log requestId/orderId = %v/%v", record["requestId"], record["orderId"])
	}
}

func TestHandleUnknownRoute(t *testing.T) {
	h := newTestHandler(&fakeStore{})
	req := events.APIGatewayV2HTTPRequest{
		RawPath: "/health",
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			RequestID: "req-404",
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: http.MethodGet,
				Path:   "/health",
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
