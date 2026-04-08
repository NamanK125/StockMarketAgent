package log

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestInitJSON(t *testing.T) {
	buf := &bytes.Buffer{}
	err := Init("INFO", "json", buf)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	ctx := WithComponent(context.Background(), "test")
	Info(ctx, "test message")

	output := buf.String()
	if output == "" {
		t.Fatalf("expected log output, got empty")
	}

	// Verify it's valid JSON
	var logEntry map[string]any
	if err := json.Unmarshal([]byte(output), &logEntry); err != nil {
		t.Fatalf("log output is not valid JSON: %v", err)
	}

	if logEntry["msg"] != "test message" {
		t.Errorf("message mismatch: got %v, want 'test message'", logEntry["msg"])
	}

	if logEntry["component"] != "test" {
		t.Errorf("component mismatch: got %v, want 'test'", logEntry["component"])
	}
}

func TestInitText(t *testing.T) {
	buf := &bytes.Buffer{}
	err := Init("INFO", "text", buf)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	ctx := WithComponent(context.Background(), "test")
	Info(ctx, "test message")

	output := buf.String()
	if output == "" {
		t.Fatalf("expected log output, got empty")
	}

	if len(output) == 0 {
		t.Fatalf("log output is empty")
	}
}

func TestWithRequestID(t *testing.T) {
	buf := &bytes.Buffer{}
	Init("INFO", "json", buf)

	requestID := "req-12345"
	ctx := WithRequestID(context.Background(), requestID)
	Info(ctx, "test message")

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(buf.String()), &logEntry); err != nil {
		t.Fatalf("failed to parse log: %v", err)
	}

	if logEntry["request_id"] != requestID {
		t.Errorf("request_id mismatch: got %v, want %v", logEntry["request_id"], requestID)
	}
}

func TestWithRequestIDGenerated(t *testing.T) {
	buf := &bytes.Buffer{}
	Init("INFO", "json", buf)

	// Empty request ID should be auto-generated
	ctx := WithRequestID(context.Background(), "")
	Info(ctx, "test message")

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(buf.String()), &logEntry); err != nil {
		t.Fatalf("failed to parse log: %v", err)
	}

	if logEntry["request_id"] == "" || logEntry["request_id"] == nil {
		t.Fatalf("request_id should be auto-generated")
	}
}

func TestWithComponent(t *testing.T) {
	buf := &bytes.Buffer{}
	Init("INFO", "json", buf)

	ctx := WithComponent(context.Background(), "api")
	Info(ctx, "test message")

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(buf.String()), &logEntry); err != nil {
		t.Fatalf("failed to parse log: %v", err)
	}

	if logEntry["component"] != "api" {
		t.Errorf("component mismatch: got %v, want 'api'", logEntry["component"])
	}
}

func TestLogLevels(t *testing.T) {
	tests := []struct {
		name     string
		level    string
		logFunc  func(context.Context, string, ...any)
		expected string
	}{
		{"DEBUG", "DEBUG", Debug, "DEBUG"},
		{"INFO", "INFO", Info, "INFO"},
		{"WARN", "WARN", Warn, "WARN"},
		{"ERROR", "ERROR", Error, "ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			Init(tt.level, "json", buf)

			ctx := context.Background()
			tt.logFunc(ctx, "test")

			var logEntry map[string]any
			if err := json.Unmarshal([]byte(buf.String()), &logEntry); err != nil {
				t.Fatalf("failed to parse log: %v", err)
			}

			if logEntry["level"] != tt.expected {
				t.Errorf("level mismatch: got %v, want %v", logEntry["level"], tt.expected)
			}
		})
	}
}

func TestGetRequestID(t *testing.T) {
	requestID := "test-req-123"
	ctx := WithRequestID(context.Background(), requestID)

	retrieved := GetRequestID(ctx)
	if retrieved != requestID {
		t.Errorf("GetRequestID mismatch: got %q, want %q", retrieved, requestID)
	}
}

func TestGetComponent(t *testing.T) {
	component := "kernel"
	ctx := WithComponent(context.Background(), component)

	retrieved := GetComponent(ctx)
	if retrieved != component {
		t.Errorf("GetComponent mismatch: got %q, want %q", retrieved, component)
	}
}

func TestContextChaining(t *testing.T) {
	buf := &bytes.Buffer{}
	Init("INFO", "json", buf)

	ctx := context.Background()
	ctx = WithRequestID(ctx, "req-123")
	ctx = WithComponent(ctx, "broker")

	Info(ctx, "test message")

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(buf.String()), &logEntry); err != nil {
		t.Fatalf("failed to parse log: %v", err)
	}

	if logEntry["request_id"] != "req-123" {
		t.Errorf("request_id mismatch: got %v, want 'req-123'", logEntry["request_id"])
	}

	if logEntry["component"] != "broker" {
		t.Errorf("component mismatch: got %v, want 'broker'", logEntry["component"])
	}
}
