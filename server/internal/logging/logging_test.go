package logging

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"learnify/server/internal/config"
)

func TestInitUsesCurrentLoggerConfig(t *testing.T) {
	previous := slog.Default()
	t.Cleanup(func() {
		slog.SetDefault(previous)
		config.SetCurrent(nil)
	})
	config.SetCurrent(&config.Config{Logger: config.LoggerConfig{Level: "warn"}})
	if err := Init(); err != nil {
		t.Fatal(err)
	}
	logger := slog.Default()
	if logger.Enabled(t.Context(), slog.LevelInfo) || !logger.Enabled(t.Context(), slog.LevelWarn) {
		t.Fatal("expected the configured warn level")
	}
}

func TestNewUsesConfiguredLevelAndJSON(t *testing.T) {
	var output bytes.Buffer
	logger, err := New(
		config.LoggerConfig{Level: "debug", Format: "json", AddSource: true},
		&output,
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	logger.Debug("debug message", "token", "not-logged-as-a-value")
	logger.Error(
		"request failed",
		"error",
		assertionError("GET https://example.test/callback?token=secret"),
	)
	actual := output.String()
	if !strings.Contains(actual, `"level":"DEBUG"`) || !strings.Contains(actual, `"source"`) ||
		strings.Contains(
			actual,
			"not-logged-as-a-value",
		) || strings.Contains(actual, "token=secret") {
		t.Fatalf("unexpected JSON log: %s", actual)
	}
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	if _, err := New(config.LoggerConfig{Level: "verbose", Format: "json"}, &bytes.Buffer{}); err == nil {
		t.Fatal("New() error = nil, want invalid level error")
	}
	if _, err := New(config.LoggerConfig{Level: "info", Format: "xml"}, &bytes.Buffer{}); err == nil {
		t.Fatal("New() error = nil, want invalid format error")
	}
}

func TestRedact(t *testing.T) {
	value := Redact(
		"POST https://example.test/callback?token=abc password=secret postgres://learnify:secret@db/learnify",
	)
	for _, secret := range []string{"token=abc", "password=secret", "learnify:secret", "?token"} {
		if strings.Contains(value, secret) {
			t.Fatalf("Redact() leaked %q in %q", secret, value)
		}
	}
}

func TestErrorRedactsMessage(t *testing.T) {
	attr := Error(assertionError("Authorization: Bearer secret"))
	if actual := attr.Value.String(); strings.Contains(actual, "secret") {
		t.Fatalf("Error() leaked secret: %q", actual)
	}
}

func TestGormLoggerSlowQueryIncludesRedactedSQL(t *testing.T) {
	var output bytes.Buffer
	logger, err := New(config.LoggerConfig{Level: "debug", Format: "json"}, &output)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	previousLogger := slog.Default()
	slog.SetDefault(logger)
	defer slog.SetDefault(previousLogger)

	GormLogger{slowThreshold: time.Millisecond}.Trace(
		context.Background(),
		time.Now().Add(-2*time.Millisecond),
		func() (string, int64) {
			return "SELECT * FROM login_session WHERE token_hash = 'secret-token'", 3
		},
		nil,
	)

	actual := output.String()
	if !strings.Contains(actual, `"msg":"gorm slow query"`) ||
		!strings.Contains(
			actual,
			`"sql":"SELECT * FROM login_session WHERE token_hash = REDACTED"`,
		) ||
		!strings.Contains(actual, `"rows":3`) {
		t.Fatalf("unexpected slow query log: %s", actual)
	}
	if strings.Contains(actual, "secret-token") {
		t.Fatalf("slow query log leaked secret: %s", actual)
	}
}

type assertionError string

func (e assertionError) Error() string { return string(e) }
