package kernel

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type KernelConfig struct {
	Kernel struct {
		DBPath       string `yaml:"db_path"`
		Broker       string `yaml:"broker"`
		HTTPPort     int    `yaml:"http_port"`
		GRPCPort     int    `yaml:"grpc_port"`
		WebhookToken string `yaml:"webhook_token"`
	} `yaml:"kernel"`

	Risk struct {
		MaxDailyDrawdownPct float64 `yaml:"max_daily_drawdown_pct"`
		CircuitHysteresisPct float64 `yaml:"circuit_hysteresis_pct"`
	} `yaml:"risk"`

	Eyes struct {
		PollIntervalSeconds int `yaml:"poll_interval_seconds"`
	} `yaml:"eyes"`

	Logging struct {
		Level  string `yaml:"level"`
		Format string `yaml:"format"`
	} `yaml:"logging"`
}

// LoadConfig loads kernel configuration from YAML file and validates required fields.
func LoadConfig(path string) (*KernelConfig, error) {
	if path == "" {
		return nil, fmt.Errorf("config path cannot be empty")
	}

	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file not found: %s", path)
	}

	// Read file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse YAML
	cfg := &KernelConfig{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse YAML config: %w", err)
	}

	// Validate required fields
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// validateConfig checks that all required fields are set and within valid ranges.
func validateConfig(cfg *KernelConfig) error {
	if cfg.Kernel.DBPath == "" {
		return fmt.Errorf("config validation: kernel.db_path is required")
	}

	if cfg.Kernel.Broker == "" {
		return fmt.Errorf("config validation: kernel.broker is required")
	}

	if cfg.Kernel.HTTPPort <= 0 || cfg.Kernel.HTTPPort > 65535 {
		return fmt.Errorf("config validation: kernel.http_port must be between 1 and 65535, got %d", cfg.Kernel.HTTPPort)
	}

	if cfg.Risk.MaxDailyDrawdownPct <= 0 || cfg.Risk.MaxDailyDrawdownPct > 1 {
		return fmt.Errorf("config validation: risk.max_daily_drawdown_pct must be between 0 and 1, got %f", cfg.Risk.MaxDailyDrawdownPct)
	}

	if cfg.Eyes.PollIntervalSeconds <= 0 {
		return fmt.Errorf("config validation: eyes.poll_interval_seconds must be positive, got %d", cfg.Eyes.PollIntervalSeconds)
	}

	if cfg.Logging.Level == "" {
		return fmt.Errorf("config validation: logging.level is required")
	}

	if cfg.Logging.Format == "" {
		return fmt.Errorf("config validation: logging.format is required")
	}

	if cfg.Kernel.GRPCPort <= 0 || cfg.Kernel.GRPCPort > 65535 {
		return fmt.Errorf("config validation: kernel.grpc_port must be between 1 and 65535, got %d", cfg.Kernel.GRPCPort)
	}

	return nil
}

// GRPCAddr returns the gRPC server address.
func (c *KernelConfig) GRPCAddr() string {
	return "localhost:" + strconv.Itoa(c.Kernel.GRPCPort)
}
