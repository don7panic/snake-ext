package logger

import (
	"context"
	"errors"
	"testing"

	"github.com/don7panic/snake"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestZapAdapter(t *testing.T) {
	core, logs := observer.New(zapcore.InfoLevel)
	logger := zap.New(core)
	adapter := NewZap(logger)

	ctx := context.Background()

	t.Run("Info", func(t *testing.T) {
		adapter.Info(ctx, "test message", snake.Field{Key: "foo", Value: "bar"})

		assert.Equal(t, 1, logs.Len())
		entry := logs.All()[0]
		assert.Equal(t, zapcore.InfoLevel, entry.Level)
		assert.Equal(t, "test message", entry.Message)
		// Check context fields
		fields := entry.ContextMap()
		assert.Equal(t, "bar", fields["foo"])

		// Reset logs for next test
		logs.TakeAll()
	})

	t.Run("Error", func(t *testing.T) {
		testErr := errors.New("something went wrong")
		adapter.Error(ctx, "error occurred", testErr, snake.Field{Key: "user_id", Value: 123})

		assert.Equal(t, 1, logs.Len())
		entry := logs.All()[0]
		assert.Equal(t, zapcore.ErrorLevel, entry.Level)
		assert.Equal(t, "error occurred", entry.Message)
		fields := entry.ContextMap()
		assert.Equal(t, "something went wrong", fields["error"])
		assert.Equal(t, int64(123), fields["user_id"])

		logs.TakeAll()
	})

	t.Run("With", func(t *testing.T) {
		loggerWith := adapter.With(snake.Field{Key: "component", Value: "api"})
		loggerWith.Info(ctx, "sub log", snake.Field{Key: "latency", Value: "10ms"})

		assert.Equal(t, 1, logs.Len())
		entry := logs.All()[0]
		assert.Equal(t, "sub log", entry.Message)
		fields := entry.ContextMap()
		assert.Equal(t, "api", fields["component"])
		assert.Equal(t, "10ms", fields["latency"])

		logs.TakeAll()
	})
}
