package logging

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

func TestNewWithWriterEmitsJSONWithBaseFields(t *testing.T) {
	var buf bytes.Buffer
	logger := NewWithWriter(&buf, "orders-api", "dev")

	logger.Info("request completed", "requestId", "req-1", "orderId", "order-1")

	var record map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &record); err != nil {
		t.Fatalf("log is not valid JSON: %v; line=%s", err, buf.String())
	}

	for _, key := range []string{"timestamp", "level", "message", "service", "environment", "requestId", "orderId"} {
		if _, ok := record[key]; !ok {
			t.Errorf("log missing key %q: %s", key, buf.String())
		}
	}
	if _, exists := record["time"]; exists {
		t.Errorf("log still contains default key 'time': %s", buf.String())
	}
	if _, exists := record["msg"]; exists {
		t.Errorf("log still contains default key 'msg': %s", buf.String())
	}
	if record["message"] != "request completed" || record["service"] != "orders-api" || record["environment"] != "dev" {
		t.Errorf("unexpected log values: %+v", record)
	}
	if record["requestId"] != "req-1" || record["orderId"] != "order-1" {
		t.Errorf("unexpected log attrs: %+v", record)
	}
	if _, err := time.Parse(time.RFC3339, record["timestamp"].(string)); err != nil {
		t.Errorf("timestamp is not RFC3339: %v", err)
	}
}
