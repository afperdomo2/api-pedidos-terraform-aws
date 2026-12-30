package publisher

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	lambdaevents "github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	eventbridgetypes "github.com/aws/aws-sdk-go-v2/service/eventbridge/types"

	"orders-api/internal/events"
)

type fakeEventPublisher struct {
	inputs  []*eventbridge.PutEventsInput
	outputs []*eventbridge.PutEventsOutput
	errs    []error
}

func (f *fakeEventPublisher) PutEvents(_ context.Context, params *eventbridge.PutEventsInput, _ ...func(*eventbridge.Options)) (*eventbridge.PutEventsOutput, error) {
	idx := len(f.inputs)
	f.inputs = append(f.inputs, params)
	if idx < len(f.errs) && f.errs[idx] != nil {
		return nil, f.errs[idx]
	}
	if idx < len(f.outputs) && f.outputs[idx] != nil {
		return f.outputs[idx], nil
	}
	return successfulPutEventsOutput("event-id"), nil
}

type fakeDynamoUpdater struct {
	inputs []*dynamodb.UpdateItemInput
	errs   []error
}

func (f *fakeDynamoUpdater) UpdateItem(_ context.Context, params *dynamodb.UpdateItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
	idx := len(f.inputs)
	f.inputs = append(f.inputs, params)
	if idx < len(f.errs) && f.errs[idx] != nil {
		return nil, f.errs[idx]
	}
	return &dynamodb.UpdateItemOutput{}, nil
}

func TestPublisherHandlePublishesPendingOutboxEventAndMarksItPublished(t *testing.T) {
	bus := &fakeEventPublisher{outputs: []*eventbridge.PutEventsOutput{successfulPutEventsOutput("bridge-event-id")}}
	dynamo := &fakeDynamoUpdater{}
	publisher := newTestPublisher(dynamo, bus)
	publisher.now = func() time.Time {
		return time.Date(2026, 12, 29, 12, 34, 56, 987654321, time.UTC)
	}

	response, err := publisher.Handle(context.Background(), lambdaevents.DynamoDBEvent{
		Records: []lambdaevents.DynamoDBEventRecord{
			newStreamRecord("stream-1", outboxNewImage("evt-0001", events.OrderCreatedType, "order-1", "PENDING")),
		},
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if len(response.BatchItemFailures) != 0 {
		t.Fatalf("BatchItemFailures = %+v, want none", response.BatchItemFailures)
	}

	if len(bus.inputs) != 1 {
		t.Fatalf("PutEvents calls = %d, want 1", len(bus.inputs))
	}
	entries := bus.inputs[0].Entries
	if len(entries) != 1 {
		t.Fatalf("PutEvents entries = %d, want 1", len(entries))
	}
	entry := entries[0]
	if got := aws.ToString(entry.EventBusName); got != "orders-bus-dev" {
		t.Errorf("EventBusName = %q, want orders-bus-dev", got)
	}
	if got := aws.ToString(entry.Source); got != events.Source {
		t.Errorf("Source = %q, want %q", got, events.Source)
	}
	if got := aws.ToString(entry.DetailType); got != events.OrderCreatedType {
		t.Errorf("DetailType = %q, want OrderCreated", got)
	}
	var detail events.OrderCreatedDetail
	if err := json.Unmarshal([]byte(aws.ToString(entry.Detail)), &detail); err != nil {
		t.Fatalf("unmarshal PutEvents detail: %v", err)
	}
	if detail.SchemaVersion != 1 || detail.EventID != "evt-0001" || detail.OrderID != "order-1" ||
		detail.CustomerID != "customer-1" || detail.Status != "PENDING" || detail.TotalCents != 3198 ||
		detail.Currency != "USD" || detail.PaymentMethod != "card_ok" ||
		detail.OccurredAt != "2026-12-17T12:00:00Z" {
		t.Errorf("PutEvents detail = %+v", detail)
	}
	if len(detail.Items) != 1 || detail.Items[0].SKU != "SKU-001" || detail.Items[0].LineTotalCents != 3198 {
		t.Errorf("PutEvents detail items = %+v", detail.Items)
	}

	if len(dynamo.inputs) != 1 {
		t.Fatalf("UpdateItem calls = %d, want 1", len(dynamo.inputs))
	}
	update := dynamo.inputs[0]
	if got := aws.ToString(update.TableName); got != "orders-dev" {
		t.Errorf("UpdateItem TableName = %q, want orders-dev", got)
	}
	if got := stringAttributeValue(t, update.Key["PK"]); got != "OUTBOX#evt-0001" {
		t.Errorf("UpdateItem PK = %q, want OUTBOX#evt-0001", got)
	}
	if got := stringAttributeValue(t, update.Key["SK"]); got != "META" {
		t.Errorf("UpdateItem SK = %q, want META", got)
	}
	if got := aws.ToString(update.ConditionExpression); got != "#status = :pending" {
		t.Errorf("ConditionExpression = %q, want #status = :pending", got)
	}
	if got := aws.ToString(update.UpdateExpression); got != "SET #status = :published, publishedAt = :publishedAt" {
		t.Errorf("UpdateExpression = %q", got)
	}
	if got := update.ExpressionAttributeNames["#status"]; got != "status" {
		t.Errorf("ExpressionAttributeNames[#status] = %q, want status", got)
	}
	if got := stringAttributeValue(t, update.ExpressionAttributeValues[":pending"]); got != "PENDING" {
		t.Errorf(":pending = %q, want PENDING", got)
	}
	if got := stringAttributeValue(t, update.ExpressionAttributeValues[":published"]); got != "PUBLISHED" {
		t.Errorf(":published = %q, want PUBLISHED", got)
	}
	if got := stringAttributeValue(t, update.ExpressionAttributeValues[":publishedAt"]); got != "2026-12-29T12:34:56Z" {
		t.Errorf(":publishedAt = %q, want 2026-12-29T12:34:56Z", got)
	}
}

func TestPublisherHandleIgnoresNonApplicableRecords(t *testing.T) {
	bus := &fakeEventPublisher{}
	dynamo := &fakeDynamoUpdater{}
	publisher := newTestPublisher(dynamo, bus)

	response, err := publisher.Handle(context.Background(), lambdaevents.DynamoDBEvent{
		Records: []lambdaevents.DynamoDBEventRecord{
			newStreamRecord("stream-order", map[string]lambdaevents.DynamoDBAttributeValue{
				"PK":         lambdaevents.NewStringAttribute("ORDER#order-1"),
				"SK":         lambdaevents.NewStringAttribute("META"),
				"entityType": lambdaevents.NewStringAttribute("Order"),
			}),
			newStreamRecord("stream-published", outboxNewImage("evt-0001", events.OrderCreatedType, "order-1", "PUBLISHED")),
			{EventID: "stream-remove", EventName: "REMOVE"},
		},
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if len(response.BatchItemFailures) != 0 {
		t.Fatalf("BatchItemFailures = %+v, want none", response.BatchItemFailures)
	}
	if len(bus.inputs) != 0 {
		t.Errorf("PutEvents calls = %d, want 0", len(bus.inputs))
	}
	if len(dynamo.inputs) != 0 {
		t.Errorf("UpdateItem calls = %d, want 0", len(dynamo.inputs))
	}
}

func TestPublisherHandleReturnsEmptyResponseWithoutRecords(t *testing.T) {
	bus := &fakeEventPublisher{}
	dynamo := &fakeDynamoUpdater{}
	publisher := newTestPublisher(dynamo, bus)

	response, err := publisher.Handle(context.Background(), lambdaevents.DynamoDBEvent{})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if len(response.BatchItemFailures) != 0 {
		t.Fatalf("BatchItemFailures = %+v, want none", response.BatchItemFailures)
	}
	if len(bus.inputs) != 0 || len(dynamo.inputs) != 0 {
		t.Errorf("calls = PutEvents(%d) UpdateItem(%d), want 0/0", len(bus.inputs), len(dynamo.inputs))
	}
}

func TestPublisherHandleReportsOnlyFailedRecords(t *testing.T) {
	putErr := errors.New("eventbridge unavailable")
	rejected := &eventbridge.PutEventsOutput{
		FailedEntryCount: 1,
		Entries: []eventbridgetypes.PutEventsResultEntry{
			{
				ErrorCode:    aws.String("AccessDeniedException"),
				ErrorMessage: aws.String("not authorized"),
			},
		},
	}
	conditionalErr := &types.ConditionalCheckFailedException{Message: aws.String("outbox event already published")}
	updateErr := errors.New("dynamo unavailable")

	bus := &fakeEventPublisher{
		errs:    []error{putErr},
		outputs: []*eventbridge.PutEventsOutput{nil, rejected},
	}
	dynamo := &fakeDynamoUpdater{
		errs: []error{conditionalErr, updateErr},
	}
	publisher := newTestPublisher(dynamo, bus)

	malformedImage := outboxNewImage("evt-malformed", events.OrderCreatedType, "order-3", "PENDING")
	delete(malformedImage, "detail")

	response, err := publisher.Handle(context.Background(), lambdaevents.DynamoDBEvent{
		Records: []lambdaevents.DynamoDBEventRecord{
			newStreamRecord("stream-put-error", outboxNewImage("evt-1", events.OrderCreatedType, "order-1", "PENDING")),
			newStreamRecord("stream-rejected", outboxNewImage("evt-2", events.OrderCreatedType, "order-2", "PENDING")),
			newStreamRecord("stream-conditional", outboxNewImage("evt-3", events.OrderCreatedType, "order-3", "PENDING")),
			newStreamRecord("stream-update-error", outboxNewImage("evt-4", events.OrderCreatedType, "order-4", "PENDING")),
			newStreamRecord("stream-malformed", malformedImage),
			newStreamRecord("stream-ok", outboxNewImage("evt-5", events.OrderCreatedType, "order-5", "PENDING")),
		},
	})
	if err != nil {
		t.Fatalf("Handle() error = %v, want nil (partial failures returned in response)", err)
	}

	wantFailures := []string{
		"stream-put-error",
		"stream-rejected",
		"stream-update-error",
		"stream-malformed",
	}
	if len(response.BatchItemFailures) != len(wantFailures) {
		t.Fatalf("BatchItemFailures = %+v, want %v", response.BatchItemFailures, wantFailures)
	}
	for i, want := range wantFailures {
		if got := response.BatchItemFailures[i].ItemIdentifier; got != want {
			t.Errorf("BatchItemFailures[%d] = %q, want %q", i, got, want)
		}
	}

	if len(bus.inputs) != 5 {
		t.Errorf("PutEvents calls = %d, want 5", len(bus.inputs))
	}
	if len(dynamo.inputs) != 3 {
		t.Errorf("UpdateItem calls = %d, want 3", len(dynamo.inputs))
	}
	for i, input := range dynamo.inputs {
		key := stringAttributeValue(t, input.Key["PK"])
		if key == "OUTBOX#evt-1" || key == "OUTBOX#evt-2" || key == "OUTBOX#evt-malformed" {
			t.Errorf("UpdateItem[%d] called for key %q after failed PutEvents/parse", i, key)
		}
	}
}

func TestCheckPutEventsOutput(t *testing.T) {
	tests := []struct {
		name    string
		output  *eventbridge.PutEventsOutput
		wantErr bool
	}{
		{name: "nil output", output: nil, wantErr: true},
		{name: "success", output: successfulPutEventsOutput("evt-1"), wantErr: false},
		{
			name: "failed entry count with detail",
			output: &eventbridge.PutEventsOutput{
				FailedEntryCount: 1,
				Entries: []eventbridgetypes.PutEventsResultEntry{
					{ErrorCode: aws.String("AccessDeniedException"), ErrorMessage: aws.String("denied")},
				},
			},
			wantErr: true,
		},
		{name: "failed entry count without entries", output: &eventbridge.PutEventsOutput{FailedEntryCount: 1}, wantErr: true},
		{name: "no entry results", output: &eventbridge.PutEventsOutput{}, wantErr: true},
		{
			name: "unexpected entry count",
			output: &eventbridge.PutEventsOutput{
				Entries: []eventbridgetypes.PutEventsResultEntry{{}, {}},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkPutEventsOutput(tt.output)
			if (err != nil) != tt.wantErr {
				t.Errorf("checkPutEventsOutput() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func newTestPublisher(dynamo DynamoDBUpdater, bus EventPublisher) *Publisher {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewPublisher(dynamo, bus, "orders-dev", "orders-bus-dev", logger)
}

func successfulPutEventsOutput(eventID string) *eventbridge.PutEventsOutput {
	return &eventbridge.PutEventsOutput{
		Entries: []eventbridgetypes.PutEventsResultEntry{
			{EventId: aws.String(eventID)},
		},
	}
}

func stringAttributeValue(t *testing.T, attribute types.AttributeValue) string {
	t.Helper()
	member, ok := attribute.(*types.AttributeValueMemberS)
	if !ok {
		t.Fatalf("attribute = %#v, want string attribute", attribute)
	}
	return member.Value
}
