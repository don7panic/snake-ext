package logger

import (
	"context"

	"github.com/don7panic/snake"
	"go.uber.org/zap"
)

// ZapLogger is an adapter for go.uber.org/zap to satisfy the snake.Logger interface
type ZapLogger struct {
	logger *zap.Logger
}

// NewZap creates a new snake.Logger adapter using the provided zap logger
// If no logger is provided, it returns a no-op logger
func NewZap(l *zap.Logger) snake.Logger {
	if l == nil {
		l = zap.NewNop()
	}
	return &ZapLogger{logger: l}
}

// Info logs an informational message
func (l *ZapLogger) Info(ctx context.Context, msg string, fields ...snake.Field) {
	l.logger.Info(msg, toZapFields(fields)...)
}

// Error logs an error message
func (l *ZapLogger) Error(ctx context.Context, msg string, err error, fields ...snake.Field) {
	zapFields := toZapFields(fields)
	zapFields = append(zapFields, zap.Error(err))
	l.logger.Error(msg, zapFields...)
}

// With returns a new logger with the given fields context
func (l *ZapLogger) With(fields ...snake.Field) snake.Logger {
	return &ZapLogger{logger: l.logger.With(toZapFields(fields)...)}
}

func toZapFields(fields []snake.Field) []zap.Field {
	zapFields := make([]zap.Field, len(fields))
	for i, f := range fields {
		zapFields[i] = zap.Any(f.Key, f.Value)
	}
	return zapFields
}
