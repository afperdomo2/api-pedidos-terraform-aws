package config

import "testing"

func TestLoadRequiresTableName(t *testing.T) {
	t.Setenv("TABLE_NAME", "")
	t.Setenv("ENVIRONMENT", "dev")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want error when TABLE_NAME is empty")
	}
}

func TestLoadDefaultsEnvironmentToDev(t *testing.T) {
	t.Setenv("TABLE_NAME", "orders-dev")
	t.Setenv("ENVIRONMENT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.TableName != "orders-dev" || cfg.Environment != "dev" {
		t.Errorf("Load() = %+v, want TableName=orders-dev Environment=dev", cfg)
	}
}

func TestLoadUsesEnvironment(t *testing.T) {
	t.Setenv("TABLE_NAME", "orders-prod")
	t.Setenv("ENVIRONMENT", "prod")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Environment != "prod" {
		t.Errorf("Environment = %q, want prod", cfg.Environment)
	}
}
