// Package validation valida los payloads de entrada de la API.
package validation

import (
	"fmt"
	"regexp"
	"strings"
)

var skuPattern = regexp.MustCompile(`^SKU-[A-Z0-9-]+$`)
var idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,128}$`)

const (
	MinItems                  = 1
	MaxItems                  = 20
	MinQuantity               = 1
	MaxQuantity               = 100
	MinUnitPriceCents         = 1
	MaxUnitPriceCents         = 100_000_000
	PaymentMethodCardOK       = "card_ok"
	PaymentMethodCardDeclined = "card_declined"
)

// ItemInput es un item tal como llega en el body de la request.
type ItemInput struct {
	SKU            string `json:"sku"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int64  `json:"unitPriceCents"`
}

// CreateOrderRequest es el body de POST /orders en la transición dev F1–F5:
// customerId viaja en el body (en F6+ saldrá del claim sub del JWT).
type CreateOrderRequest struct {
	CustomerID    string      `json:"customerId"`
	Items         []ItemInput `json:"items"`
	PaymentMethod string      `json:"paymentMethod"`
}

// FieldError describe un error de validación de un campo.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// IsValidIdempotencyKey indica si la clave cumple el contrato de la API.
func IsValidIdempotencyKey(key string) bool {
	return idempotencyKeyPattern.MatchString(key)
}

// ValidateCreateOrder valida las reglas de negocio del body de creación de pedido.
// Devuelve una lista vacía si el request es válido.
func ValidateCreateOrder(req CreateOrderRequest) []FieldError {
	var errs []FieldError
	addError := func(field, message string) {
		errs = append(errs, FieldError{Field: field, Message: message})
	}

	if strings.TrimSpace(req.CustomerID) == "" {
		addError("customerId", "customerId is required")
	}

	if len(req.Items) < MinItems || len(req.Items) > MaxItems {
		addError("items", fmt.Sprintf("items must contain between %d and %d entries", MinItems, MaxItems))
	}

	seenSKUs := make(map[string]struct{}, len(req.Items))
	for i, item := range req.Items {
		prefix := fmt.Sprintf("items[%d]", i)

		if !skuPattern.MatchString(item.SKU) {
			addError(prefix+".sku", "sku must match pattern SKU-[A-Z0-9-]+")
		} else if _, exists := seenSKUs[item.SKU]; exists {
			addError(prefix+".sku", "duplicate sku: "+item.SKU)
		} else {
			seenSKUs[item.SKU] = struct{}{}
		}

		if item.Quantity < MinQuantity || item.Quantity > MaxQuantity {
			addError(prefix+".quantity", fmt.Sprintf("quantity must be between %d and %d", MinQuantity, MaxQuantity))
		}

		if item.UnitPriceCents < MinUnitPriceCents || item.UnitPriceCents > MaxUnitPriceCents {
			addError(prefix+".unitPriceCents", fmt.Sprintf("unitPriceCents must be between %d and %d", MinUnitPriceCents, MaxUnitPriceCents))
		}
	}

	if req.PaymentMethod != PaymentMethodCardOK && req.PaymentMethod != PaymentMethodCardDeclined {
		addError("paymentMethod", "paymentMethod must be card_ok or card_declined")
	}

	return errs
}
