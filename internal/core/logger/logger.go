package logger

import "log/slog"

func Error(tag string, args ...any) {
	slog.Error(tag, args...)
}

func Info(tag string, args ...any) {
	slog.Info(tag, args...)
}

func Warn(tag string, args ...any) {
	slog.Warn(tag, args...)
}
