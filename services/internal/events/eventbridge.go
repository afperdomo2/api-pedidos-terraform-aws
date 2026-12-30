package events

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	eventbridgetypes "github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
)

// Source es el origen común de todos los eventos de dominio publicados en el bus.
const Source = "com.orders.service"

// NewPutEventsEntry construye la entrada de PutEvents para un evento de outbox.
// EventBridge agrega al entregar el envelope los campos version, id, account,
// time, region y resources; aquí solo se envían source, detail-type, detail y bus.
func NewPutEventsEntry(eventBusName, detailType string, detail json.RawMessage) (eventbridgetypes.PutEventsRequestEntry, error) {
	busName := strings.TrimSpace(eventBusName)
	if busName == "" {
		return eventbridgetypes.PutEventsRequestEntry{}, fmt.Errorf("event bus name is required")
	}

	eventType := strings.TrimSpace(detailType)
	if eventType == "" {
		return eventbridgetypes.PutEventsRequestEntry{}, fmt.Errorf("detail type is required")
	}

	if len(detail) == 0 || !json.Valid(detail) {
		return eventbridgetypes.PutEventsRequestEntry{}, fmt.Errorf("detail must be valid JSON")
	}
	var detailObject map[string]json.RawMessage
	if err := json.Unmarshal(detail, &detailObject); err != nil || detailObject == nil {
		return eventbridgetypes.PutEventsRequestEntry{}, fmt.Errorf("detail must be a JSON object")
	}

	return eventbridgetypes.PutEventsRequestEntry{
		EventBusName: aws.String(busName),
		Source:       aws.String(Source),
		DetailType:   aws.String(eventType),
		Detail:       aws.String(string(detail)),
	}, nil
}
