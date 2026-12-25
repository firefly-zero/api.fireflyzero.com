package apitest

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"github.com/lmittmann/tint"
)

// Setup a colorful log handler.
func newTestLogHandler(t *testing.T) slog.Handler {
	t.Helper()
	handler := tint.NewTextHandler(os.Stdout, &tint.Options{Level: slog.LevelDebug, ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		err, isError := a.Value.Any().(error)
		if isError {
			aErr := tint.Err(err)
			aErr.Key = a.Key
			return aErr
		}
		return a
	}})
	return LogTestHandler{handler, t}
}

type LogTestHandler struct {
	h slog.Handler
	t *testing.T
}

// Enabled implements slog.Handler.
func (h LogTestHandler) Enabled(ctx context.Context, lvl slog.Level) bool {
	return h.h.Enabled(ctx, lvl)
}

// WithAttrs implements slog.Handler.
func (h LogTestHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandler := h.h.WithAttrs(attrs)
	return LogTestHandler{newHandler, h.t}
}

// WithGroup implements slog.Handler.
func (h LogTestHandler) WithGroup(name string) slog.Handler {
	newHandler := h.h.WithGroup(name)
	return LogTestHandler{newHandler, h.t}
}

func (h LogTestHandler) Handle(ctx context.Context, rec slog.Record) error {
	err := h.h.Handle(ctx, rec)
	if rec.Level == slog.LevelError {
		h.t.Errorf("unexpected error logged: %v", rec.Message)
	}
	if rec.Level == slog.LevelWarn {
		h.t.Errorf("unexpected warning logged: %v", rec.Message)
	}
	return err
}
