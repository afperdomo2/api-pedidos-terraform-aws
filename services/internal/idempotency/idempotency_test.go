package idempotency

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"orders-api/internal/validation"
)

func requestFromJSON(t *testing.T, body string) validation.CreateOrderRequest {
	t.Helper()

	var request validation.CreateOrderRequest
	if err := json.Unmarshal([]byte(body), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	return request
}

func TestHashRequestCanonicalizesObjectOrderWhitespaceAndCustomerID(t *testing.T) {
	first := requestFromJSON(t, `{"customerId":" customer-1 ","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":1599}],"paymentMethod":"card_ok"}`)
	second := requestFromJSON(t, "{\n  \"paymentMethod\": \"card_ok\",\n  \"items\": [{\"unitPriceCents\":1599,\"quantity\":1,\"sku\":\"SKU-001\"}],\n  \"customerId\": \"customer-1\"\n}")

	firstHash, err := HashRequest(first)
	if err != nil {
		t.Fatalf("HashRequest(first) error = %v", err)
	}
	secondHash, err := HashRequest(second)
	if err != nil {
		t.Fatalf("HashRequest(second) error = %v", err)
	}
	if firstHash != secondHash {
		t.Errorf("canonical hashes differ: %s != %s", firstHash, secondHash)
	}
	if len(firstHash) != 64 || strings.ToLower(firstHash) != firstHash {
		t.Errorf("hash = %q, want 64-character lowercase hex", firstHash)
	}
}

func TestHashRequestChangesWhenValuesOrItemOrderChange(t *testing.T) {
	base := requestFromJSON(t, `{"customerId":"customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":1599},{"sku":"SKU-002","quantity":1,"unitPriceCents":500}],"paymentMethod":"card_ok"}`)
	changedValue := requestFromJSON(t, `{"customerId":"customer-1","items":[{"sku":"SKU-001","quantity":2,"unitPriceCents":1599},{"sku":"SKU-002","quantity":1,"unitPriceCents":500}],"paymentMethod":"card_ok"}`)
	reorderedItems := requestFromJSON(t, `{"customerId":"customer-1","items":[{"sku":"SKU-002","quantity":1,"unitPriceCents":500},{"sku":"SKU-001","quantity":1,"unitPriceCents":1599}],"paymentMethod":"card_ok"}`)

	baseHash, err := HashRequest(base)
	if err != nil {
		t.Fatalf("HashRequest(base) error = %v", err)
	}
	changedHash, err := HashRequest(changedValue)
	if err != nil {
		t.Fatalf("HashRequest(changedValue) error = %v", err)
	}
	reorderedHash, err := HashRequest(reorderedItems)
	if err != nil {
		t.Fatalf("HashRequest(reorderedItems) error = %v", err)
	}
	if baseHash == changedHash {
		t.Error("hash did not change when a request value changed")
	}
	if baseHash == reorderedHash {
		t.Error("hash did not change when item order changed")
	}
}

func TestNewRecordSetsResponseAndExpiration(t *testing.T) {
	createdAt := time.Date(2026, 12, 22, 16, 0, 0, 0, time.FixedZone("test", -5*60*60))
	record := NewRecord(
		"customer-1",
		"order-key-0001",
		"request-hash",
		201,
		[]byte(`{"orderId":"order-1"}`),
		createdAt,
	)

	expectedCreatedAt := createdAt.UTC()
	if record.CreatedAt != expectedCreatedAt.Format(time.RFC3339) {
		t.Errorf("CreatedAt = %q, want %q", record.CreatedAt, expectedCreatedAt.Format(time.RFC3339))
	}
	if record.ExpiresAt != expectedCreatedAt.Add(RecordTTL).Unix() {
		t.Errorf("ExpiresAt = %d, want %d", record.ExpiresAt, expectedCreatedAt.Add(RecordTTL).Unix())
	}
	if record.CustomerID != "customer-1" || record.Key != "order-key-0001" || record.RequestHash != "request-hash" {
		t.Errorf("record identity/hash = %+v", record)
	}
	if record.ResponseStatus != 201 || record.ResponseBody != `{"orderId":"order-1"}` {
		t.Errorf("record response = %d/%q", record.ResponseStatus, record.ResponseBody)
	}
}
