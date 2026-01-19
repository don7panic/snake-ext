package logger

import (
	"context"

	"github.com/don7panic/snake"
	"github.com/sirupsen/logrus"
)

// LogrusLogger is an adapter for sirupsen/logrus to satisfy the snake.Logger interface
type LogrusLogger struct {
	logger logrus.FieldLogger
}

// NewLogrus creates a new snake.Logger adapter using the provided logrus logger/entry
// If no logger is provided, it uses the standard logrus logger
func NewLogrus(l logrus.FieldLogger) snake.Logger {
	if l == nil {
		l = logrus.StandardLogger()
	}
	return &LogrusLogger{logger: l}
}

// Info logs an informational message
func (l *LogrusLogger) Info(ctx context.Context, msg string, fields ...snake.Field) {
	logFields := make(logrus.Fields, len(fields))
	for _, f := range fields {
		logFields[f.Key] = f.Value
	}
	l.logger.WithFields(logFields).Info(msg)
}

// Error logs an error message
func (l *LogrusLogger) Error(ctx context.Context, msg string, err error, fields ...snake.Field) {
	logFields := make(logrus.Fields, len(fields))
	for _, f := range fields {
		logFields[f.Key] = f.Value
	}
	l.logger.WithFields(logFields).WithError(err).Error(msg)
}

// With returns a new logger with the given fields context
func (l *LogrusLogger) With(fields ...snake.Field) snake.Logger {
	logFields := make(logrus.Fields, len(fields))
	for _, f := range fields {
		logFields[f.Key] = f.Value
	}
	return &LogrusLogger{logger: l.logger.WithFields(logFields)}
}
