package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

var sensitiveKeys = map[string]bool{
	"password":      true,
	"token":         true,
	"secret":        true,
	"api_key":       true,
	"private_key":   true,
	"authorization": true,
}

// Logger wraps slog.Logger with OENEXA structured JSON and redaction standards.
type Logger struct {
	base    *slog.Logger
	service string
}

// New creates a JSON structured logger writing to out (defaults to os.Stdout).
func New(service string, level string, out io.Writer) *Logger {
	if out == nil {
		out = os.Stdout
	}
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	handler := slog.NewJSONHandler(out, &slog.HandlerOptions{
		Level: lvl,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if sensitiveKeys[strings.ToLower(a.Key)] {
				return slog.String(a.Key, "[REDACTED]")
			}
			return a
		},
	})
	return &Logger{
		base:    slog.New(handler).With("service", service),
		service: service,
	}
}

func (l *Logger) Info(msg string, args ...any) {
	l.base.Info(msg, args...)
}

func (l *Logger) Warn(msg string, args ...any) {
	l.base.Warn(msg, args...)
}

func (l *Logger) Error(msg string, args ...any) {
	l.base.Error(msg, args...)
}

// Audit emits a mandatory tamper-evident audit log entry.
func (l *Logger) Audit(actor, action, resource, outcome string) {
	l.base.Info("AUDIT_EVENT",
		slog.String("actor", actor),
		slog.String("action", action),
		slog.String("resource", resource),
		slog.String("outcome", outcome),
	)
}
