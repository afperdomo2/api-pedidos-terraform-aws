package publisher

import (
	"encoding/json"
	"fmt"

	lambdaevents "github.com/aws/aws-lambda-go/events"

	"orders-api/internal/outbox"
)

const (
	entityTypeOutboxEvent = "OutboxEvent"
	outboxSKMeta          = "META"
)

// StreamRecord contiene los datos de un item OutboxEvent PENDING leído desde DynamoDB Streams.
type StreamRecord struct {
	PK          string
	SK          string
	EventID     string
	EventType   string
	AggregateID string
	Detail      json.RawMessage
}

// ParseStreamRecord extrae un StreamRecord de un registro de DynamoDB Streams.
// Devuelve found=false cuando el registro no es un OutboxEvent PENDING y debe ignorarse.
func ParseStreamRecord(record lambdaevents.DynamoDBEventRecord) (StreamRecord, bool, error) {
	image := record.Change.NewImage
	if len(image) == 0 {
		return StreamRecord{}, false, nil
	}

	entityType, ok, err := stringAttribute(image, "entityType")
	if err != nil {
		return StreamRecord{}, false, nil
	}
	if !ok || entityType != entityTypeOutboxEvent {
		return StreamRecord{}, false, nil
	}

	status, ok, err := stringAttribute(image, "status")
	if err != nil {
		return StreamRecord{}, false, fmt.Errorf("outbox status: %w", err)
	}
	if !ok {
		return StreamRecord{}, false, fmt.Errorf("outbox status is required")
	}
	if outbox.OutboxStatus(status) != outbox.OutboxStatusPending {
		return StreamRecord{}, false, nil
	}

	pk, err := requiredStringAttribute(image, "PK")
	if err != nil {
		return StreamRecord{}, false, err
	}
	sk, err := requiredStringAttribute(image, "SK")
	if err != nil {
		return StreamRecord{}, false, err
	}
	eventID, err := requiredStringAttribute(image, "eventId")
	if err != nil {
		return StreamRecord{}, false, err
	}
	eventType, err := requiredStringAttribute(image, "eventType")
	if err != nil {
		return StreamRecord{}, false, err
	}
	aggregateID, err := requiredStringAttribute(image, "aggregateId")
	if err != nil {
		return StreamRecord{}, false, err
	}

	if pk != "OUTBOX#"+eventID {
		return StreamRecord{}, false, fmt.Errorf("outbox PK %q does not match eventId %q", pk, eventID)
	}
	if sk != outboxSKMeta {
		return StreamRecord{}, false, fmt.Errorf("outbox SK = %q, want %q", sk, outboxSKMeta)
	}

	detailAttribute, ok := image["detail"]
	if !ok {
		return StreamRecord{}, false, fmt.Errorf("outbox detail is required")
	}
	if detailAttribute.DataType() != lambdaevents.DataTypeMap {
		return StreamRecord{}, false, fmt.Errorf("outbox detail must be a map")
	}
	detailValue, err := attributeValueToJSON(detailAttribute)
	if err != nil {
		return StreamRecord{}, false, fmt.Errorf("convert outbox detail: %w", err)
	}
	detailJSON, err := json.Marshal(detailValue)
	if err != nil {
		return StreamRecord{}, false, fmt.Errorf("marshal outbox detail: %w", err)
	}

	return StreamRecord{
		PK:          pk,
		SK:          sk,
		EventID:     eventID,
		EventType:   eventType,
		AggregateID: aggregateID,
		Detail:      detailJSON,
	}, true, nil
}

// stringAttribute lee un atributo string de la imagen de Streams; found=false si no existe.
func stringAttribute(image map[string]lambdaevents.DynamoDBAttributeValue, name string) (string, bool, error) {
	attribute, ok := image[name]
	if !ok {
		return "", false, nil
	}
	if attribute.DataType() != lambdaevents.DataTypeString {
		return "", true, fmt.Errorf("attribute %q must be a string", name)
	}
	return attribute.String(), true, nil
}

// requiredStringAttribute lee un atributo string obligatorio y no vacío de la imagen de Streams.
func requiredStringAttribute(image map[string]lambdaevents.DynamoDBAttributeValue, name string) (string, error) {
	value, ok, err := stringAttribute(image, name)
	if err != nil {
		return "", err
	}
	if !ok || value == "" {
		return "", fmt.Errorf("outbox attribute %q is required", name)
	}
	return value, nil
}

// attributeValueToJSON convierte recursivamente un atributo de DynamoDB a un valor JSON plano.
func attributeValueToJSON(attribute lambdaevents.DynamoDBAttributeValue) (any, error) {
	switch attribute.DataType() {
	case lambdaevents.DataTypeString:
		return attribute.String(), nil
	case lambdaevents.DataTypeNumber:
		return json.Number(attribute.Number()), nil
	case lambdaevents.DataTypeBoolean:
		return attribute.Boolean(), nil
	case lambdaevents.DataTypeNull:
		return nil, nil
	case lambdaevents.DataTypeMap:
		source := attribute.Map()
		converted := make(map[string]any, len(source))
		for key, value := range source {
			item, err := attributeValueToJSON(value)
			if err != nil {
				return nil, err
			}
			converted[key] = item
		}
		return converted, nil
	case lambdaevents.DataTypeList:
		source := attribute.List()
		converted := make([]any, len(source))
		for i, value := range source {
			item, err := attributeValueToJSON(value)
			if err != nil {
				return nil, err
			}
			converted[i] = item
		}
		return converted, nil
	default:
		return nil, fmt.Errorf("unsupported DynamoDB attribute type %d", attribute.DataType())
	}
}
