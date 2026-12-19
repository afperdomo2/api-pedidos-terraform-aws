// Package httpapi contiene helpers y handlers HTTP para API Gateway HTTP API v2.
package httpapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"orders-api/internal/domain"
	"orders-api/internal/validation"
)

// OrderStore es la parte del repositorio que usa el handler HTTP.
type OrderStore interface {
	CreateOrder(ctx context.Context, order domain.Order) error
	GetOrder(ctx context.Context, orderID string) (domain.Order, error)
}

// Handler atiende los eventos de API Gateway HTTP API (payload v2.0).
type Handler struct {
	store OrderStore
	now   func() time.Time
}

// NewHandler crea un handler con reloj inyectable (por defecto time.Now).
func NewHandler(store OrderStore) *Handler {
	return &Handler{store: store, now: time.Now}
}

// Handle enruta las requests del HTTP API: POST /orders y GET /orders/{orderId}.
func (h *Handler) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	method := req.RequestContext.HTTP.Method
	path := req.RawPath

	if method == http.MethodPost && path == "/orders" {
		return h.handleCreateOrder(ctx, req), nil
	}
	if method == http.MethodGet {
		if orderID, ok := orderIDFromRequest(req); ok {
			return h.handleGetOrder(ctx, req, orderID), nil
		}
	}

	return errorResponse(http.StatusNotFound, "ROUTE_NOT_FOUND", "route not found", requestID(req), nil), nil
}

func (h *Handler) handleGetOrder(ctx context.Context, req events.APIGatewayV2HTTPRequest, orderID string) events.APIGatewayV2HTTPResponse {
	reqID := requestID(req)

	order, err := h.store.GetOrder(ctx, orderID)
	if err != nil {
		if errors.Is(err, domain.ErrOrderNotFound) {
			return errorResponse(http.StatusNotFound, "ORDER_NOT_FOUND", "order not found", reqID, nil)
		}
		return errorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", reqID, nil)
	}

	responseBody, err := json.Marshal(order)
	if err != nil {
		return errorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", reqID, nil)
	}

	return jsonResponse(http.StatusOK, responseBody)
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

func (h *Handler) handleCreateOrder(ctx context.Context, req events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	reqID := requestID(req)

	body := req.Body
	if req.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(body)
		if err != nil {
			return validationErrorResponse(reqID, []validation.FieldError{{
				Field:   "body",
				Message: "request body must be valid base64",
			}})
		}
		body = string(decoded)
	}

	var input validation.CreateOrderRequest
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		return validationErrorResponse(reqID, []validation.FieldError{{
			Field:   "body",
			Message: "request body must be valid JSON with only allowed fields",
		}})
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return validationErrorResponse(reqID, []validation.FieldError{{
			Field:   "body",
			Message: "request body must contain a single JSON object",
		}})
	}

	if fieldErrors := validation.ValidateCreateOrder(input); len(fieldErrors) > 0 {
		return validationErrorResponse(reqID, fieldErrors)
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
		return errorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", reqID, nil)
	}

	if err := h.store.CreateOrder(ctx, order); err != nil {
		return errorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", reqID, nil)
	}

	responseBody, err := json.Marshal(order)
	if err != nil {
		return errorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", reqID, nil)
	}

	return jsonResponse(http.StatusCreated, responseBody)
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
