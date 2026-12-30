// Package publisher consume eventos del outbox desde DynamoDB Streams y los publica en EventBridge.
package publisher

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	lambdaevents "github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	eventbridgetypes "github.com/aws/aws-sdk-go-v2/service/eventbridge/types"

	"orders-api/internal/events"
	"orders-api/internal/outbox"
)

// DynamoDBUpdater es la parte del cliente DynamoDB que usa el publisher para actualizar el outbox.
type DynamoDBUpdater interface {
	UpdateItem(ctx context.Context, params *dynamodb.UpdateItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error)
}

// EventPublisher es la parte del cliente EventBridge que usa el publisher.
type EventPublisher interface {
	PutEvents(ctx context.Context, params *eventbridge.PutEventsInput, optFns ...func(*eventbridge.Options)) (*eventbridge.PutEventsOutput, error)
}

// Publisher consume registros de DynamoDB Streams y publica los eventos del outbox.
type Publisher struct {
	dynamo       DynamoDBUpdater
	eventBridge  EventPublisher
	tableName    string
	eventBusName string
	logger       *slog.Logger
	now          func() time.Time
}

// NewPublisher crea un publisher con reloj y logger inyectables.
func NewPublisher(dynamo DynamoDBUpdater, eventBridge EventPublisher, tableName, eventBusName string, logger *slog.Logger) *Publisher {
	if logger == nil {
		logger = slog.Default()
	}
	return &Publisher{
		dynamo:       dynamo,
		eventBridge:  eventBridge,
		tableName:    tableName,
		eventBusName: eventBusName,
		logger:       logger,
		now:          time.Now,
	}
}

// Handle procesa el batch de DynamoDB Streams y devuelve solo los registros fallidos.
func (p *Publisher) Handle(ctx context.Context, event lambdaevents.DynamoDBEvent) (lambdaevents.DynamoDBEventResponse, error) {
	response := lambdaevents.DynamoDBEventResponse{}
	for _, streamRecord := range event.Records {
		if err := p.handleRecord(ctx, streamRecord); err != nil {
			p.logger.Error("outbox record failed", "streamEventId", streamRecord.EventID, "error", err.Error())
			response.BatchItemFailures = append(response.BatchItemFailures, lambdaevents.DynamoDBBatchItemFailure{
				ItemIdentifier: streamRecord.EventID,
			})
		}
	}
	return response, nil
}

// handleRecord procesa un registro de Streams: ignora los no aplicables, publica el evento y marca el outbox.
func (p *Publisher) handleRecord(ctx context.Context, streamRecord lambdaevents.DynamoDBEventRecord) error {
	record, found, err := ParseStreamRecord(streamRecord)
	if err != nil {
		return fmt.Errorf("parse stream record %s: %w", streamRecord.EventID, err)
	}
	if !found {
		return nil
	}

	entry, err := events.NewPutEventsEntry(p.eventBusName, record.EventType, record.Detail)
	if err != nil {
		return fmt.Errorf("build event entry for %s: %w", record.EventID, err)
	}

	output, err := p.eventBridge.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []eventbridgetypes.PutEventsRequestEntry{entry},
	})
	if err != nil {
		return fmt.Errorf("put event %s: %w", record.EventID, err)
	}
	if err := checkPutEventsOutput(output); err != nil {
		return fmt.Errorf("put event %s: %w", record.EventID, err)
	}

	if err := p.markPublished(ctx, record); err != nil {
		if isConditionalCheckFailure(err) {
			p.logger.Info("outbox event already published", "eventId", record.EventID, "eventType", record.EventType)
			return nil
		}
		return fmt.Errorf("mark outbox event %s published: %w", record.EventID, err)
	}

	p.logger.Info("outbox event published",
		"eventId", record.EventID,
		"eventType", record.EventType,
		"orderId", record.AggregateID,
	)
	return nil
}

// checkPutEventsOutput valida que EventBridge haya aceptado exactamente la entrada enviada.
func checkPutEventsOutput(output *eventbridge.PutEventsOutput) error {
	if output == nil {
		return fmt.Errorf("eventbridge returned no output")
	}
	if output.FailedEntryCount > 0 {
		if len(output.Entries) > 0 && output.Entries[0].ErrorCode != nil {
			return fmt.Errorf("eventbridge rejected entry: %s: %s",
				aws.ToString(output.Entries[0].ErrorCode),
				aws.ToString(output.Entries[0].ErrorMessage),
			)
		}
		return fmt.Errorf("eventbridge rejected %d entry(ies)", output.FailedEntryCount)
	}
	if len(output.Entries) != 1 {
		return fmt.Errorf("eventbridge returned %d entry results, want 1", len(output.Entries))
	}
	return nil
}

// markPublished actualiza el item del outbox a PUBLISHED solo si sigue en PENDING.
func (p *Publisher) markPublished(ctx context.Context, record StreamRecord) error {
	publishedAt := p.now().UTC().Truncate(time.Second).Format(time.RFC3339)
	_, err := p.dynamo.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(p.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: record.PK},
			"SK": &types.AttributeValueMemberS{Value: record.SK},
		},
		UpdateExpression:    aws.String("SET #status = :published, publishedAt = :publishedAt"),
		ConditionExpression: aws.String("#status = :pending"),
		ExpressionAttributeNames: map[string]string{
			"#status": "status",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pending":     &types.AttributeValueMemberS{Value: string(outbox.OutboxStatusPending)},
			":published":   &types.AttributeValueMemberS{Value: string(outbox.OutboxStatusPublished)},
			":publishedAt": &types.AttributeValueMemberS{Value: publishedAt},
		},
	})
	return err
}

// isConditionalCheckFailure indica si el error de DynamoDB es una condición fallida.
func isConditionalCheckFailure(err error) bool {
	var conditionalCheckFailed *types.ConditionalCheckFailedException
	return errors.As(err, &conditionalCheckFailed)
}
