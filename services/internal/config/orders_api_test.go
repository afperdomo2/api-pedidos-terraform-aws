package config

import "testing"

func TestLoadOrdersAPIRequiresTableName(t *testing.T) {
	t.Setenv("TABLE_NAME", "")
	t.Setenv("ENVIRONMENT", "dev")

	if _, err := LoadOrdersAPI(); err == nil {
		t.Fatal("LoadOrdersAPI() error = nil, want error when TABLE_NAME is empty")
	}
}

func TestLoadOrdersAPIDefaultsEnvironmentToDev(t *testing.T) {
	t.Setenv("TABLE_NAME", "orders-dev")
	t.Setenv("ENVIRONMENT", "")

	cfg, err := LoadOrdersAPI()
	if err != nil {
		t.Fatalf("LoadOrdersAPI() error = %v", err)
	}
	if cfg.TableName != "orders-dev" || cfg.Environment != "dev" {
		t.Errorf("LoadOrdersAPI() = %+v, want TableName=orders-dev Environment=dev", cfg)
	}
}

func TestLoadOrdersAPIUsesEnvironment(t *testing.T) {
	t.Setenv("TABLE_NAME", "orders-prod")
	t.Setenv("ENVIRONMENT", "prod")

	cfg, err := LoadOrdersAPI()
	if err != nil {
		t.Fatalf("LoadOrdersAPI() error = %v", err)
	}
	if cfg.Environment != "prod" {
		t.Errorf("Environment = %q, want prod", cfg.Environment)
	}
}
