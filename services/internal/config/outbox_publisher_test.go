package config

import "testing"

func TestLoadOutboxPublisherRequiresTableName(t *testing.T) {
	t.Setenv("TABLE_NAME", "")
	t.Setenv("EVENT_BUS_NAME", "orders-bus-dev")
	t.Setenv("ENVIRONMENT", "dev")

	if _, err := LoadOutboxPublisher(); err == nil {
		t.Fatal("LoadOutboxPublisher() error = nil, want error when TABLE_NAME is empty")
	}
}

func TestLoadOutboxPublisherRequiresEventBusName(t *testing.T) {
	t.Setenv("TABLE_NAME", "orders-dev")
	t.Setenv("EVENT_BUS_NAME", "")
	t.Setenv("ENVIRONMENT", "dev")

	if _, err := LoadOutboxPublisher(); err == nil {
		t.Fatal("LoadOutboxPublisher() error = nil, want error when EVENT_BUS_NAME is empty")
	}
}

func TestLoadOutboxPublisherDefaultsEnvironmentToDev(t *testing.T) {
	t.Setenv("TABLE_NAME", "orders-dev")
	t.Setenv("EVENT_BUS_NAME", "orders-bus-dev")
	t.Setenv("ENVIRONMENT", "")

	cfg, err := LoadOutboxPublisher()
	if err != nil {
		t.Fatalf("LoadOutboxPublisher() error = %v", err)
	}
	if cfg.TableName != "orders-dev" || cfg.EventBusName != "orders-bus-dev" || cfg.Environment != "dev" {
		t.Errorf("LoadOutboxPublisher() = %+v", cfg)
	}
}

func TestLoadOutboxPublisherUsesEnvironment(t *testing.T) {
	t.Setenv("TABLE_NAME", "orders-prod")
	t.Setenv("EVENT_BUS_NAME", "orders-bus-prod")
	t.Setenv("ENVIRONMENT", "prod")

	cfg, err := LoadOutboxPublisher()
	if err != nil {
		t.Fatalf("LoadOutboxPublisher() error = %v", err)
	}
	if cfg.Environment != "prod" || cfg.EventBusName != "orders-bus-prod" {
		t.Errorf("LoadOutboxPublisher() = %+v, want Environment=prod EventBusName=orders-bus-prod", cfg)
	}
}
