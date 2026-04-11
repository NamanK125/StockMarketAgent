package kernel

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigSuccess(t *testing.T) {
	// Create a temporary config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.yaml")

	content := `kernel:
  db_path: "./data/ledger.db"
  broker: "paper"
  http_port: 8080
  grpc_port: 9090
  webhook_token: "test-token"

risk:
  max_daily_drawdown_pct: 0.08
  circuit_hysteresis_pct: 0.01

eyes:
  poll_interval_seconds: 5

logging:
  level: "INFO"
  format: "json"
`

	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Kernel.DBPath != "./data/ledger.db" {
		t.Errorf("db_path mismatch: got %q, want %q", cfg.Kernel.DBPath, "./data/ledger.db")
	}

	if cfg.Kernel.Broker != "paper" {
		t.Errorf("broker mismatch: got %q, want %q", cfg.Kernel.Broker, "paper")
	}

	if cfg.Kernel.HTTPPort != 8080 {
		t.Errorf("http_port mismatch: got %d, want 8080", cfg.Kernel.HTTPPort)
	}

	if cfg.Risk.MaxDailyDrawdownPct != 0.08 {
		t.Errorf("max_daily_drawdown_pct mismatch: got %f, want 0.08", cfg.Risk.MaxDailyDrawdownPct)
	}

	if cfg.Eyes.PollIntervalSeconds != 5 {
		t.Errorf("poll_interval_seconds mismatch: got %d, want 5", cfg.Eyes.PollIntervalSeconds)
	}

	if cfg.Logging.Level != "INFO" {
		t.Errorf("logging.level mismatch: got %q, want %q", cfg.Logging.Level, "INFO")
	}

	if cfg.Logging.Format != "json" {
		t.Errorf("logging.format mismatch: got %q, want %q", cfg.Logging.Format, "json")
	}
}

func TestLoadConfigFileNotFound(t *testing.T) {
	_, err := LoadConfig("/nonexistent/config.yaml")
	if err == nil {
		t.Fatalf("expected error for missing file, got nil")
	}
}

func TestLoadConfigEmptyPath(t *testing.T) {
	_, err := LoadConfig("")
	if err == nil {
		t.Fatalf("expected error for empty path, got nil")
	}
}

func TestLoadConfigInvalidPort(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.yaml")

	content := `kernel:
  db_path: "./data/ledger.db"
  broker: "paper"
  http_port: 99999
  grpc_port: 9090
  webhook_token: "test-token"

risk:
  max_daily_drawdown_pct: 0.08
  circuit_hysteresis_pct: 0.01

eyes:
  poll_interval_seconds: 5

logging:
  level: "INFO"
  format: "json"
`

	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	_, err := LoadConfig(configPath)
	if err == nil {
		t.Fatalf("expected validation error for invalid port, got nil")
	}
}

func TestLoadConfigMissingRequiredField(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.yaml")

	content := `kernel:
  broker: "paper"
  http_port: 8080
  grpc_port: 9090
  webhook_token: "test-token"

risk:
  max_daily_drawdown_pct: 0.08
  circuit_hysteresis_pct: 0.01

eyes:
  poll_interval_seconds: 5

logging:
  level: "INFO"
  format: "json"
`

	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	_, err := LoadConfig(configPath)
	if err == nil {
		t.Fatalf("expected validation error for missing db_path, got nil")
	}
}
