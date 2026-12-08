package logger

import (
	"io"
	"log/slog"
)

type Config struct {
	// 打印日志的最低级别
	Level     slog.Level
	Json      bool
	AddSource bool
}

func New(w io.Writer, config Config) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level:     config.Level,
		AddSource: config.AddSource,
	}

	var handler slog.Handler
	if config.Json {
		handler = slog.NewJSONHandler(w, opts)
	} else {
		handler = slog.NewTextHandler(w, opts)
	}
	return slog.New(handler)
}
