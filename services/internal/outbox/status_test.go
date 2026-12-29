package outbox

import "testing"

func TestOutboxStatusIsValid(t *testing.T) {
	tests := []struct {
		name   string
		status OutboxStatus
		want   bool
	}{
		{name: "pending", status: OutboxStatusPending, want: true},
		{name: "published", status: OutboxStatusPublished, want: true},
		{name: "unknown", status: OutboxStatus("FAILED"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.IsValid(); got != tt.want {
				t.Errorf("OutboxStatus(%q).IsValid() = %t, want %t", tt.status, got, tt.want)
			}
		})
	}
}
