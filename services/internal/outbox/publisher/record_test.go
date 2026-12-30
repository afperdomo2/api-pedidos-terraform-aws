package publisher

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	lambdaevents "github.com/aws/aws-lambda-go/events"

	"orders-api/internal/domain"
	"orders-api/internal/events"
)

func TestParseStreamRecordExtractsPendingOutboxEvent(t *testing.T) {
	streamRecord := newStreamRecord("stream-1", outboxNewImage("evt-0001", events.OrderCreatedType, "order-1", "PENDING"))

	record, found, err := ParseStreamRecord(streamRecord)
	if err != nil {
		t.Fatalf("ParseStreamRecord() error = %v", err)
	}
	if !found {
		t.Fatal("ParseStreamRecord() found = false, want true")
	}
	if record.PK != "OUTBOX#evt-0001" || record.SK != "META" {
		t.Errorf("keys = %q/%q, want OUTBOX#evt-0001/META", record.PK, record.SK)
	}
	if record.EventID != "evt-0001" {
		t.Errorf("EventID = %q, want evt-0001", record.EventID)
	}
	if record.EventType != events.OrderCreatedType {
		t.Errorf("EventType = %q, want OrderCreated", record.EventType)
	}
	if record.AggregateID != "order-1" {
		t.Errorf("AggregateID = %q, want order-1", record.AggregateID)
	}

	var detail events.OrderCreatedDetail
	if err := json.Unmarshal(record.Detail, &detail); err != nil {
		t.Fatalf("unmarshal detail JSON %q: %v", record.Detail, err)
	}
	if detail.SchemaVersion != events.OrderEventSchemaVersion ||
		detail.EventID != "evt-0001" ||
		detail.OrderID != "order-1" ||
		detail.CustomerID != "customer-1" ||
		detail.Status != domain.OrderStatusPending ||
		detail.TotalCents != 3198 ||
		detail.Currency != "USD" ||
		detail.PaymentMethod != domain.PaymentMethodCardOK ||
		detail.OccurredAt != "2026-12-17T12:00:00Z" {
		t.Errorf("detail = %+v", detail)
	}
	expectedItems := []events.OrderCreatedItem{
		{
			SKU:            "SKU-001",
			Quantity:       2,
			UnitPriceCents: 1599,
			LineTotalCents: 3198,
		},
	}
	if !reflect.DeepEqual(detail.Items, expectedItems) {
		t.Errorf("detail.Items = %+v, want %+v", detail.Items, expectedItems)
	}

	var detailFields map[string]json.RawMessage
	if err := json.Unmarshal(record.Detail, &detailFields); err != nil {
		t.Fatalf("unmarshal detail fields: %v", err)
	}
	if len(detailFields) != 10 {
		t.Errorf("detail has %d fields, want 10", len(detailFields))
	}
	if strings.Contains(string(record.Detail), `"S"`) || strings.Contains(string(record.Detail), `"N"`) {
		t.Errorf("detail contains DynamoDB type wrappers: %s", record.Detail)
	}
}

func TestParseStreamRecordIgnoresNonApplicableRecords(t *testing.T) {
	tests := []struct {
		name   string
		record lambdaevents.DynamoDBEventRecord
	}{
		{
			name: "non-outbox entity",
			record: newStreamRecord("stream-order", map[string]lambdaevents.DynamoDBAttributeValue{
				"PK":         lambdaevents.NewStringAttribute("ORDER#order-1"),
				"SK":         lambdaevents.NewStringAttribute("META"),
				"entityType": lambdaevents.NewStringAttribute("Order"),
				"status":     lambdaevents.NewStringAttribute("PENDING"),
			}),
		},
		{
			name:   "published outbox event",
			record: newStreamRecord("stream-published", outboxNewImage("evt-0001", events.OrderCreatedType, "order-1", "PUBLISHED")),
		},
		{
			name:   "removed item without new image",
			record: lambdaevents.DynamoDBEventRecord{EventID: "stream-remove", EventName: "REMOVE"},
		},
		{
			name: "non-string entity type",
			record: newStreamRecord("stream-non-string", map[string]lambdaevents.DynamoDBAttributeValue{
				"entityType": lambdaevents.NewNumberAttribute("1"),
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record, found, err := ParseStreamRecord(tt.record)
			if err != nil {
				t.Fatalf("ParseStreamRecord() error = %v, want nil", err)
			}
			if found {
				t.Fatalf("ParseStreamRecord() found = true (%+v), want false", record)
			}
		})
	}
}

func TestParseStreamRecordRejectsMalformedOutboxEvent(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(map[string]lambdaevents.DynamoDBAttributeValue)
	}{
		{
			name: "missing status",
			mutate: func(image map[string]lambdaevents.DynamoDBAttributeValue) {
				delete(image, "status")
			},
		},
		{
			name: "non-string status",
			mutate: func(image map[string]lambdaevents.DynamoDBAttributeValue) {
				image["status"] = lambdaevents.NewNumberAttribute("1")
			},
		},
		{
			name: "missing event id",
			mutate: func(image map[string]lambdaevents.DynamoDBAttributeValue) {
				delete(image, "eventId")
			},
		},
		{
			name: "missing event type",
			mutate: func(image map[string]lambdaevents.DynamoDBAttributeValue) {
				delete(image, "eventType")
			},
		},
		{
			name: "missing aggregate id",
			mutate: func(image map[string]lambdaevents.DynamoDBAttributeValue) {
				delete(image, "aggregateId")
			},
		},
		{
			name: "missing PK",
			mutate: func(image map[string]lambdaevents.DynamoDBAttributeValue) {
				delete(image, "PK")
			},
		},
		{
			name: "PK does not match event id",
			mutate: func(image map[string]lambdaevents.DynamoDBAttributeValue) {
				image["PK"] = lambdaevents.NewStringAttribute("OUTBOX#other-event")
			},
		},
		{
			name: "unexpected SK",
			mutate: func(image map[string]lambdaevents.DynamoDBAttributeValue) {
				image["SK"] = lambdaevents.NewStringAttribute("OTHER")
			},
		},
		{
			name: "missing detail",
			mutate: func(image map[string]lambdaevents.DynamoDBAttributeValue) {
				delete(image, "detail")
			},
		},
		{
			name: "detail is not a map",
			mutate: func(image map[string]lambdaevents.DynamoDBAttributeValue) {
				image["detail"] = lambdaevents.NewStringAttribute("{}")
			},
		},
		{
			name: "detail contains unsupported type",
			mutate: func(image map[string]lambdaevents.DynamoDBAttributeValue) {
				image["detail"] = lambdaevents.NewMapAttribute(map[string]lambdaevents.DynamoDBAttributeValue{
					"tags": lambdaevents.NewStringSetAttribute([]string{"a", "b"}),
				})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			image := outboxNewImage("evt-0001", events.OrderCreatedType, "order-1", "PENDING")
			tt.mutate(image)

			record, found, err := ParseStreamRecord(newStreamRecord("stream-1", image))
			if err == nil {
				t.Fatalf("ParseStreamRecord() error = nil, want error (record=%+v, found=%t)", record, found)
			}
			if found {
				t.Fatal("ParseStreamRecord() found = true, want false on error")
			}
		})
	}
}

func TestAttributeValueToJSON(t *testing.T) {
	attribute := lambdaevents.NewMapAttribute(map[string]lambdaevents.DynamoDBAttributeValue{
		"number": lambdaevents.NewNumberAttribute("1.5"),
		"bool":   lambdaevents.NewBooleanAttribute(true),
		"null":   lambdaevents.NewNullAttribute(),
		"list": lambdaevents.NewListAttribute([]lambdaevents.DynamoDBAttributeValue{
			lambdaevents.NewStringAttribute("value"),
			lambdaevents.NewNumberAttribute("2"),
		}),
	})

	value, err := attributeValueToJSON(attribute)
	if err != nil {
		t.Fatalf("attributeValueToJSON() error = %v", err)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	want := `{"bool":true,"list":["value",2],"null":null,"number":1.5}`
	if string(encoded) != want {
		t.Errorf("JSON = %s, want %s", encoded, want)
	}

	if _, err := attributeValueToJSON(lambdaevents.NewStringSetAttribute([]string{"x"})); err == nil {
		t.Fatal("attributeValueToJSON(string set) error = nil, want error")
	}
}

func newStreamRecord(eventID string, image map[string]lambdaevents.DynamoDBAttributeValue) lambdaevents.DynamoDBEventRecord {
	return lambdaevents.DynamoDBEventRecord{
		EventID:   eventID,
		EventName: "INSERT",
		Change: lambdaevents.DynamoDBStreamRecord{
			NewImage: image,
		},
	}
}

func outboxNewImage(eventID, eventType, orderID, status string) map[string]lambdaevents.DynamoDBAttributeValue {
	detail := lambdaevents.NewMapAttribute(map[string]lambdaevents.DynamoDBAttributeValue{
		"schemaVersion": lambdaevents.NewNumberAttribute("1"),
		"eventId":       lambdaevents.NewStringAttribute(eventID),
		"orderId":       lambdaevents.NewStringAttribute(orderID),
		"customerId":    lambdaevents.NewStringAttribute("customer-1"),
		"status":        lambdaevents.NewStringAttribute("PENDING"),
		"items": lambdaevents.NewListAttribute([]lambdaevents.DynamoDBAttributeValue{
			lambdaevents.NewMapAttribute(map[string]lambdaevents.DynamoDBAttributeValue{
				"sku":            lambdaevents.NewStringAttribute("SKU-001"),
				"quantity":       lambdaevents.NewNumberAttribute("2"),
				"unitPriceCents": lambdaevents.NewNumberAttribute("1599"),
				"lineTotalCents": lambdaevents.NewNumberAttribute("3198"),
			}),
		}),
		"totalCents":    lambdaevents.NewNumberAttribute("3198"),
		"currency":      lambdaevents.NewStringAttribute("USD"),
		"paymentMethod": lambdaevents.NewStringAttribute("card_ok"),
		"occurredAt":    lambdaevents.NewStringAttribute("2026-12-17T12:00:00Z"),
	})

	return map[string]lambdaevents.DynamoDBAttributeValue{
		"PK":          lambdaevents.NewStringAttribute("OUTBOX#" + eventID),
		"SK":          lambdaevents.NewStringAttribute("META"),
		"entityType":  lambdaevents.NewStringAttribute(entityTypeOutboxEvent),
		"eventId":     lambdaevents.NewStringAttribute(eventID),
		"eventType":   lambdaevents.NewStringAttribute(eventType),
		"aggregateId": lambdaevents.NewStringAttribute(orderID),
		"detail":      detail,
		"status":      lambdaevents.NewStringAttribute(status),
		"createdAt":   lambdaevents.NewStringAttribute("2026-12-17T12:00:00Z"),
		"expiresAt":   lambdaevents.NewNumberAttribute("1766707200"),
	}
}
