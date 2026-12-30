package events

import (
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func TestNewPutEventsEntryBuildsDomainEvent(t *testing.T) {
	detail := json.RawMessage(`{"schemaVersion":1,"eventId":"evt-1","orderId":"order-1"}`)

	entry, err := NewPutEventsEntry("orders-bus-dev", OrderCreatedType, detail)
	if err != nil {
		t.Fatalf("NewPutEventsEntry() error = %v", err)
	}

	if got := aws.ToString(entry.EventBusName); got != "orders-bus-dev" {
		t.Errorf("EventBusName = %q, want orders-bus-dev", got)
	}
	if got := aws.ToString(entry.Source); got != Source {
		t.Errorf("Source = %q, want %q", got, Source)
	}
	if got := aws.ToString(entry.DetailType); got != OrderCreatedType {
		t.Errorf("DetailType = %q, want %q", got, OrderCreatedType)
	}
	if got := aws.ToString(entry.Detail); got != string(detail) {
		t.Errorf("Detail = %q, want %q", got, string(detail))
	}
	if entry.Time != nil {
		t.Errorf("Time = %v, want nil (EventBridge assigns timestamp)", entry.Time)
	}
}

func TestNewPutEventsEntryTrimsConfiguredNames(t *testing.T) {
	entry, err := NewPutEventsEntry(" orders-bus-dev ", " OrderCreated ", json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("NewPutEventsEntry() error = %v", err)
	}
	if got := aws.ToString(entry.EventBusName); got != "orders-bus-dev" {
		t.Errorf("EventBusName = %q, want orders-bus-dev", got)
	}
	if got := aws.ToString(entry.DetailType); got != OrderCreatedType {
		t.Errorf("DetailType = %q, want OrderCreated", got)
	}
}

func TestNewPutEventsEntryRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name       string
		eventBus   string
		detailType string
		detail     json.RawMessage
	}{
		{name: "empty bus", eventBus: "", detailType: OrderCreatedType, detail: json.RawMessage(`{}`)},
		{name: "blank bus", eventBus: "   ", detailType: OrderCreatedType, detail: json.RawMessage(`{}`)},
		{name: "empty detail type", eventBus: "orders-bus-dev", detailType: "", detail: json.RawMessage(`{}`)},
		{name: "nil detail", eventBus: "orders-bus-dev", detailType: OrderCreatedType, detail: nil},
		{name: "invalid detail", eventBus: "orders-bus-dev", detailType: OrderCreatedType, detail: json.RawMessage(`{"eventId":`)},
		{name: "array detail", eventBus: "orders-bus-dev", detailType: OrderCreatedType, detail: json.RawMessage(`[]`)},
		{name: "null detail", eventBus: "orders-bus-dev", detailType: OrderCreatedType, detail: json.RawMessage(`null`)},
		{name: "scalar detail", eventBus: "orders-bus-dev", detailType: OrderCreatedType, detail: json.RawMessage(`"text"`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewPutEventsEntry(tt.eventBus, tt.detailType, tt.detail); err == nil {
				t.Fatal("NewPutEventsEntry() error = nil, want error")
			}
		})
	}
}
