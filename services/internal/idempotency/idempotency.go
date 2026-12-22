// Package idempotency calcula hashes canónicos y prepara sus registros para DynamoDB.
package idempotency

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"orders-api/internal/validation"
)

const RecordTTL = 24 * time.Hour

// Record contiene los datos de idempotencia que se escriben junto con el pedido.
type Record struct {
	CustomerID     string
	Key            string
	RequestHash    string
	ResponseStatus int
	ResponseBody   string
	CreatedAt      string
	ExpiresAt      int64
}

// HashRequest calcula el hash de la solicitud validada en su representación JSON canónica.
func HashRequest(request validation.CreateOrderRequest) (string, error) {
	request.CustomerID = strings.TrimSpace(request.CustomerID)
	canonicalBody, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("marshal canonical create-order request: %w", err)
	}

	hash := sha256.Sum256(canonicalBody)
	return hex.EncodeToString(hash[:]), nil
}

// NewRecord prepara el registro de idempotencia para la respuesta original de la API.
func NewRecord(customerID, key, requestHash string, responseStatus int, responseBody []byte, createdAt time.Time) Record {
	createdAt = createdAt.UTC()
	return Record{
		CustomerID:     customerID,
		Key:            key,
		RequestHash:    requestHash,
		ResponseStatus: responseStatus,
		ResponseBody:   string(responseBody),
		CreatedAt:      createdAt.Format(time.RFC3339),
		ExpiresAt:      createdAt.Add(RecordTTL).Unix(),
	}
}
