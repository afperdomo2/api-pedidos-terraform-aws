// Package logging configura los logs JSON estructurados del servicio.
package logging

import (
	"io"
	"log/slog"
	"os"
	"time"
)

// New crea un logger JSON hacia stdout con los campos base del servicio.
func New(service, environment string) *slog.Logger {
	return NewWithWriter(os.Stdout, service, environment)
}

// NewWithWriter permite inyectar un writer (por ejemplo en tests) manteniendo JSON.
func NewWithWriter(w io.Writer, service, environment string) *slog.Logger {
	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: slog.LevelInfo,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) > 0 {
				return a
			}
			switch a.Key {
			case slog.TimeKey:
				a.Key = "timestamp"
				if t, ok := a.Value.Any().(time.Time); ok {
					a.Value = slog.StringValue(t.UTC().Format(time.RFC3339))
				}
			case slog.MessageKey:
				a.Key = "message"
			}
			return a
		},
	})

	return slog.New(handler).With(
		"service", service,
		"environment", environment,
	)
}
