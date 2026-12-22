// Package httpapi contiene helpers y handlers HTTP para API Gateway HTTP API v2.
package httpapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"orders-api/internal/domain"
	"orders-api/internal/idempotency"
	"orders-api/internal/validation"
)

// OrderStore es la parte del repositorio que usa el handler HTTP.
type OrderStore interface {
	CreateOrder(ctx context.Context, order domain.Order, idempotencyRecord idempotency.Record) error
	GetIdempotencyRecord(ctx context.Context, customerID, key string) (idempotency.Record, error)
	GetOrder(ctx context.Context, orderID string) (domain.Order, error)
}

// Handler atiende los eventos de API Gateway HTTP API (payload v2.0).
type Handler struct {
	store  OrderStore
	logger *slog.Logger
	now    func() time.Time
}

// NewHandler crea un handler con logger y reloj inyectables.
func NewHandler(store OrderStore, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{store: store, logger: logger, now: time.Now}
}

type requestResult struct {
	response events.APIGatewayV2HTTPResponse
	outcome  string
	orderID  string
	err      error
}

// Handle enruta las requests del HTTP API y emite un log JSON por request.
func (h *Handler) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	started := time.Now()
	route, result := h.route(ctx, req)
	h.logRequest(ctx, req, route, result, time.Since(started))

	return result.response, nil
}

func (h *Handler) route(ctx context.Context, req events.APIGatewayV2HTTPRequest) (string, requestResult) {
	notFound := requestResult{
		response: errorResponse(http.StatusNotFound, "ROUTE_NOT_FOUND", "route not found", requestID(req), nil),
		outcome:  "route_not_found",
	}

	if req.RouteKey != "" {
		switch req.RouteKey {
		case "POST /orders":
			return "POST /orders", h.handleCreateOrder(ctx, req)
		case "GET /orders/{orderId}":
			if orderID, ok := orderIDFromRequest(req); ok {
				return "GET /orders/{orderId}", h.handleGetOrder(ctx, req, orderID)
			}
		}

		return "unknown", notFound
	}

	method := req.RequestContext.HTTP.Method
	path := req.RawPath

	if method == http.MethodPost && path == "/orders" {
		return "POST /orders", h.handleCreateOrder(ctx, req)
	}
	if method == http.MethodGet {
		if orderID, ok := orderIDFromRequest(req); ok {
			return "GET /orders/{orderId}", h.handleGetOrder(ctx, req, orderID)
		}
	}

	return "unknown", notFound
}

func (h *Handler) handleCreateOrder(ctx context.Context, req events.APIGatewayV2HTTPRequest) requestResult {
	reqID := requestID(req)

	idempotencyKey, hasIdempotencyKey := headerValue(req.Headers, "Idempotency-Key")
	if !hasIdempotencyKey || idempotencyKey == "" {
		return requestResult{
			response: errorResponse(http.StatusBadRequest, "IDEMPOTENCY_KEY_REQUIRED", "Idempotency-Key header is required", reqID, nil),
			outcome:  "validation_error",
		}
	}
	if !validation.IsValidIdempotencyKey(idempotencyKey) {
		return requestResult{
			response: validationErrorResponse(reqID, []validation.FieldError{{
				Field:   "Idempotency-Key",
				Message: "must match ^[A-Za-z0-9_-]{8,128}$",
			}}),
			outcome: "validation_error",
		}
	}

	body := req.Body
	if req.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(body)
		if err != nil {
			return requestResult{
				response: validationErrorResponse(reqID, []validation.FieldError{{
					Field:   "body",
					Message: "request body must be valid base64",
				}}),
				outcome: "validation_error",
			}
		}
		body = string(decoded)
	}

	var input validation.CreateOrderRequest
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		return requestResult{
			response: validationErrorResponse(reqID, []validation.FieldError{{
				Field:   "body",
				Message: "request body must be valid JSON with only allowed fields",
			}}),
			outcome: "validation_error",
		}
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return requestResult{
			response: validationErrorResponse(reqID, []validation.FieldError{{
				Field:   "body",
				Message: "request body must contain a single JSON object",
			}}),
			outcome: "validation_error",
		}
	}

	if fieldErrors := validation.ValidateCreateOrder(input); len(fieldErrors) > 0 {
		return requestResult{
			response: validationErrorResponse(reqID, fieldErrors),
			outcome:  "validation_error",
		}
	}

	requestHash, err := idempotency.HashRequest(input)
	if err != nil {
		return internalErrorResult(reqID, err)
	}

	items := make([]domain.OrderItem, len(input.Items))
	for i, item := range input.Items {
		items[i] = domain.OrderItem{
			SKU:            item.SKU,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
		}
	}

	order, err := domain.NewOrder(
		strings.TrimSpace(input.CustomerID),
		items,
		domain.PaymentMethod(input.PaymentMethod),
		h.now(),
	)
	if err != nil {
		return internalErrorResult(reqID, err)
	}

	responseBody, err := json.Marshal(order)
	if err != nil {
		return internalErrorResult(reqID, err)
	}

	idempotencyRecord := idempotency.NewRecord(
		order.CustomerID,
		idempotencyKey,
		requestHash,
		http.StatusCreated,
		responseBody,
		order.CreatedAt,
	)
	if err := h.store.CreateOrder(ctx, order, idempotencyRecord); err != nil {
		if errors.Is(err, domain.ErrIdempotencyKeyAlreadyUsed) {
			storedRecord, readErr := h.store.GetIdempotencyRecord(ctx, order.CustomerID, idempotencyKey)
			if readErr != nil {
				return internalErrorResult(reqID, readErr)
			}
			if storedRecord.RequestHash != requestHash {
				return requestResult{
					response: errorResponse(
						http.StatusConflict,
						"IDEMPOTENCY_CONFLICT",
						"Idempotency-Key was already used with a different request payload",
						reqID,
						nil,
					),
					outcome: "idempotency_conflict",
				}
			}

			var storedOrder domain.Order
			if err := json.Unmarshal([]byte(storedRecord.ResponseBody), &storedOrder); err != nil {
				return internalErrorResult(reqID, err)
			}
			if storedOrder.OrderID == "" || storedRecord.ResponseStatus < http.StatusOK || storedRecord.ResponseStatus > 599 {
				return internalErrorResult(reqID, errors.New("stored idempotency response is invalid"))
			}

			response := jsonResponse(storedRecord.ResponseStatus, []byte(storedRecord.ResponseBody))
			response.Headers["Idempotency-Replayed"] = "true"
			return requestResult{
				response: response,
				outcome:  "replayed",
				orderID:  storedOrder.OrderID,
			}
		}
		return internalErrorResult(reqID, err)
	}

	response := jsonResponse(http.StatusCreated, responseBody)
	response.Headers["Idempotency-Replayed"] = "false"
	return requestResult{
		response: response,
		outcome:  "created",
		orderID:  order.OrderID,
	}
}

func (h *Handler) handleGetOrder(ctx context.Context, req events.APIGatewayV2HTTPRequest, orderID string) requestResult {
	reqID := requestID(req)

	order, err := h.store.GetOrder(ctx, orderID)
	if err != nil {
		if errors.Is(err, domain.ErrOrderNotFound) {
			return requestResult{
				response: errorResponse(http.StatusNotFound, "ORDER_NOT_FOUND", "order not found", reqID, nil),
				outcome:  "order_not_found",
				orderID:  orderID,
			}
		}
		result := internalErrorResult(reqID, err)
		result.orderID = orderID
		return result
	}

	responseBody, err := json.Marshal(order)
	if err != nil {
		result := internalErrorResult(reqID, err)
		result.orderID = orderID
		return result
	}

	return requestResult{
		response: jsonResponse(http.StatusOK, responseBody),
		outcome:  "retrieved",
		orderID:  orderID,
	}
}

func (h *Handler) logRequest(ctx context.Context, req events.APIGatewayV2HTTPRequest, route string, result requestResult, duration time.Duration) {
	level := slog.LevelInfo
	if result.response.StatusCode >= http.StatusInternalServerError {
		level = slog.LevelError
	} else if result.response.StatusCode >= http.StatusBadRequest {
		level = slog.LevelWarn
	}

	attrs := []any{
		"route", route,
		"method", req.RequestContext.HTTP.Method,
		"statusCode", result.response.StatusCode,
		"outcome", result.outcome,
		"durationMs", duration.Milliseconds(),
		"requestId", requestID(req),
	}
	if result.orderID != "" {
		attrs = append(attrs, "orderId", result.orderID)
	}
	if result.err != nil {
		attrs = append(attrs, "error", result.err.Error())
	}

	// Nunca se incluyen body, headers, tokens ni customerId en los logs.
	h.logger.Log(ctx, level, "request completed", attrs...)
}

func internalErrorResult(reqID string, err error) requestResult {
	return requestResult{
		response: errorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", reqID, nil),
		outcome:  "internal_error",
		err:      err,
	}
}

func orderIDFromRequest(req events.APIGatewayV2HTTPRequest) (string, bool) {
	if orderID := strings.TrimSpace(req.PathParameters["orderId"]); orderID != "" {
		return orderID, true
	}

	const prefix = "/orders/"
	if !strings.HasPrefix(req.RawPath, prefix) {
		return "", false
	}

	orderID := strings.TrimPrefix(req.RawPath, prefix)
	if orderID == "" || strings.Contains(orderID, "/") {
		return "", false
	}

	return orderID, true
}

func headerValue(headers map[string]string, name string) (string, bool) {
	for key, value := range headers {
		if strings.EqualFold(key, name) {
			return value, true
		}
	}
	return "", false
}

func validationErrorResponse(reqID string, details []validation.FieldError) events.APIGatewayV2HTTPResponse {
	return errorResponse(
		http.StatusBadRequest,
		"VALIDATION_ERROR",
		"request validation failed",
		reqID,
		details,
	)
}

type errorEnvelope struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code      string                  `json:"code"`
	Message   string                  `json:"message"`
	RequestID string                  `json:"requestId,omitempty"`
	Details   []validation.FieldError `json:"details,omitempty"`
}

func errorResponse(status int, code, message, reqID string, details []validation.FieldError) events.APIGatewayV2HTTPResponse {
	payload, _ := json.Marshal(errorEnvelope{
		Error: errorDetail{
			Code:      code,
			Message:   message,
			RequestID: reqID,
			Details:   details,
		},
	})

	return jsonResponse(status, payload)
}

func jsonResponse(status int, body []byte) events.APIGatewayV2HTTPResponse {
	return events.APIGatewayV2HTTPResponse{
		StatusCode: status,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(body),
	}
}

func requestID(req events.APIGatewayV2HTTPRequest) string {
	return req.RequestContext.RequestID
}
