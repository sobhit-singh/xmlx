package logger

import (
	"log/slog"
	"os"
)

// Logger wraps slog.Logger with convenient methods
type Logger struct {
	logger *slog.Logger
	level  slog.Level
}

// New creates a new logger with the specified level
func New(level slog.Level) *Logger {
	opts := &slog.HandlerOptions{
		Level: level,
	}
	handler := slog.NewTextHandler(os.Stderr, opts)
	return &Logger{
		logger: slog.New(handler),
		level:  level,
	}
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, args ...any) {
	l.logger.Debug(msg, args...)
}

// Info logs an info message
func (l *Logger) Info(msg string, args ...any) {
	l.logger.Info(msg, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, args ...any) {
	l.logger.Warn(msg, args...)
}

// Error logs an error message
func (l *Logger) Error(msg string, args ...any) {
	l.logger.Error(msg, args...)
}

// WithGroup adds a group to the logger
func (l *Logger) WithGroup(name string) *Logger {
	return &Logger{
		logger: l.logger.WithGroup(name),
		level:  l.level,
	}
}

// WithAttrs adds attributes to the logger
func (l *Logger) WithAttrs(attrs ...slog.Attr) *Logger {
	anyAttrs := make([]any, len(attrs))
	for i, a := range attrs {
		anyAttrs[i] = a
	}
	return &Logger{
		logger: l.logger.With(anyAttrs...),
		level:  l.level,
	}
}

// Level returns the current log level
func (l *Logger) Level() slog.Level {
	return l.level
}
