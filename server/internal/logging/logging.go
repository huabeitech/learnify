package logging

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const defaultSlowQueryThreshold = 200 * time.Millisecond

var (
	keyValuePattern = regexp.MustCompile(
		`(?i)\b([\w."]*(?:password|passwd|token|authorization|dsn|secret)[\w."]*)(\s*[=:]\s*)[^\s,;]+`,
	)
	authorizationPattern = regexp.MustCompile(`(?i)\bauthorization\s*[:=]\s*(?:bearer\s+)?[^\s,;]+`)
	dsnPattern           = regexp.MustCompile(`(?i)\b(postgres(?:ql)?|mysql)://[^\s@]+@`)
	queryPattern         = regexp.MustCompile(`https?://[^\s?]+\?[^\s]+`)
)

// Config controls the process-wide structured logger.
type Config struct {
	Level     string `yaml:"level"     env:"LOGGER_LEVEL"      default:"info"`
	Format    string `yaml:"format"    env:"LOGGER_FORMAT"     default:"json"`
	AddSource bool   `yaml:"addSource" env:"LOGGER_ADD_SOURCE"`
}

// Init installs the process-wide logger. Application logs intentionally go to
// stdout so containers need no file collection configuration.
func Init(cfg Config) error {
	logger, err := New(cfg, os.Stdout)
	if err != nil {
		return err
	}
	slog.SetDefault(logger)
	return nil
}

// New creates a logger without changing the process-wide default.
func New(cfg Config, output io.Writer) (*slog.Logger, error) {
	level, err := parseLevel(cfg.Level)
	if err != nil {
		return nil, err
	}
	options := &slog.HandlerOptions{AddSource: cfg.AddSource, Level: level}
	switch strings.ToLower(strings.TrimSpace(cfg.Format)) {
	case "", "json":
		return slog.New(redactingHandler{next: slog.NewJSONHandler(output, options)}), nil
	case "text":
		return slog.New(redactingHandler{next: slog.NewTextHandler(output, options)}), nil
	default:
		return nil, fmt.Errorf("invalid logger format %q, want json or text", cfg.Format)
	}
}

type redactingHandler struct{ next slog.Handler }

func (h redactingHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h redactingHandler) Handle(ctx context.Context, record slog.Record) error {
	copy := slog.NewRecord(record.Time, record.Level, Redact(record.Message), record.PC)
	record.Attrs(func(attr slog.Attr) bool {
		copy.AddAttrs(redactAttr(attr))
		return true
	})
	return h.next.Handle(ctx, copy)
}

func (h redactingHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	redacted := make([]slog.Attr, len(attrs))
	for index, attr := range attrs {
		redacted[index] = redactAttr(attr)
	}
	return redactingHandler{next: h.next.WithAttrs(redacted)}
}

func (h redactingHandler) WithGroup(name string) slog.Handler {
	return redactingHandler{next: h.next.WithGroup(name)}
}

func redactAttr(attr slog.Attr) slog.Attr {
	if isSensitiveKey(attr.Key) {
		return slog.String(attr.Key, "REDACTED")
	}
	switch attr.Value.Kind() {
	case slog.KindString:
		return slog.String(attr.Key, Redact(attr.Value.String()))
	case slog.KindAny:
		if err, ok := attr.Value.Any().(error); ok {
			return slog.String(attr.Key, Redact(err.Error()))
		}
	case slog.KindGroup:
		children := attr.Value.Group()
		redacted := make([]slog.Attr, len(children))
		for index, child := range children {
			redacted[index] = redactAttr(child)
		}
		return slog.Group(attr.Key, attrsToAny(redacted)...)
	}
	return attr
}

func attrsToAny(attrs []slog.Attr) []any {
	result := make([]any, len(attrs))
	for index := range attrs {
		result[index] = attrs[index]
	}
	return result
}

func isSensitiveKey(key string) bool {
	key = strings.ToLower(key)
	for _, term := range []string{"token", "password", "authorization", "dsn", "secret"} {
		if strings.Contains(key, term) {
			return true
		}
	}
	return false
}

func parseLevel(value string) (slog.Level, error) {
	if strings.TrimSpace(value) == "" {
		return slog.LevelInfo, nil
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(strings.ToUpper(strings.TrimSpace(value)))); err != nil {
		return 0, fmt.Errorf("invalid logger level %q: %w", value, err)
	}
	return level, nil
}

// Error turns an error into a safe structured logging attribute.
func Error(err error) slog.Attr {
	if err == nil {
		return slog.String("error", "")
	}
	return slog.String("error", Redact(err.Error()))
}

// Redact removes credentials and URL query strings before values reach logs.
func Redact(value string) string {
	value = queryPattern.ReplaceAllStringFunc(value, func(raw string) string {
		if index := strings.IndexByte(raw, '?'); index >= 0 {
			return raw[:index]
		}
		return raw
	})
	value = dsnPattern.ReplaceAllString(value, "$1://REDACTED@")
	value = authorizationPattern.ReplaceAllString(value, "Authorization=REDACTED")
	return keyValuePattern.ReplaceAllString(value, "${1}${2}REDACTED")
}

// GormLogger emits only errors and slow-query summaries. SQL text is redacted
// before logging because bound values may include credentials or other sensitive data.
type GormLogger struct {
	slowThreshold time.Duration
}

func NewGormLogger() gormlogger.Interface {
	return GormLogger{slowThreshold: defaultSlowQueryThreshold}
}

func (l GormLogger) LogMode(gormlogger.LogLevel) gormlogger.Interface { return l }

func (GormLogger) Info(context.Context, string, ...any) {}

func (GormLogger) Warn(_ context.Context, message string, args ...any) {
	slog.Warn("gorm warning", "message", Redact(fmt.Sprintf(message, args...)))
}

func (GormLogger) Error(_ context.Context, message string, args ...any) {
	slog.Error("gorm error", "message", Redact(fmt.Sprintf(message, args...)))
}

func (l GormLogger) Trace(
	_ context.Context,
	started time.Time,
	fc func() (string, int64),
	err error,
) {
	sql, rows := fc()
	sql = Redact(sql)
	duration := time.Since(started)
	if err != nil && !errorsIsRecordNotFound(err) {
		slog.Error(
			"gorm query failed",
			"duration_ms",
			duration.Milliseconds(),
			"rows",
			rows,
			"sql",
			sql,
			Error(err),
		)
		return
	}
	if duration > l.slowThreshold {
		slog.Warn(
			"gorm slow query",
			"duration_ms",
			duration.Milliseconds(),
			"rows",
			rows,
			"sql",
			sql,
		)
	}
}

func errorsIsRecordNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }

type privateSQLValues struct{}

// PrivateSQL keeps uploaded document contents out of slow-query and error logs.
func PrivateSQL(ctx context.Context) context.Context {
	return context.WithValue(ctx, privateSQLValues{}, true)
}
func (GormLogger) ParamsFilter(ctx context.Context, sql string, values ...any) (string, []any) {
	if ctx.Value(privateSQLValues{}) == true {
		return sql, nil
	}
	return sql, values
}
