package logger

import (
	"log/slog"
	"os"
)

const (
	Local = "local"
	Dev   = "dev"
	Prod  = "prod"
)

func SetupLogger(env string) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,

		// Переименование стандартных полей
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.TimeKey:
				a.Key = "timestamp"
			case slog.MessageKey:
				a.Key = "message"
			case slog.LevelKey:
				a.Key = "level"
			}
			return a
		},
	}

	var handler slog.Handler

	switch env {
	case Local:
		handler = slog.NewTextHandler(os.Stdout, opts)

	case Dev:
		handler = slog.NewJSONHandler(os.Stdout, opts)

	case Prod:
		opts.Level = slog.LevelInfo
		handler = slog.NewJSONHandler(os.Stdout, opts)

	default:
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	// Глобальные поля (service + hostname)
	log := slog.New(handler).With(
		slog.String("service", "order-service"),
		slog.String("hostname", "order-service-789abc"),
		slog.String("request_id", "startup-001"),
	)

	return log
}
