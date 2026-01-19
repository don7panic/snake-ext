package logger

import (
	"context"
	"errors"
	"testing"

	"github.com/don7panic/snake"
	"github.com/sirupsen/logrus"
	"github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/assert"
)

func TestLogrusAdapter(t *testing.T) {
	// Create a test logger and hook to capture logs
	logger, hook := test.NewNullLogger()
	adapter := NewLogrus(logger)

	ctx := context.Background()

	t.Run("Info", func(t *testing.T) {
		adapter.Info(ctx, "test message", snake.Field{Key: "foo", Value: "bar"})

		assert.Equal(t, 1, len(hook.Entries))
		entry := hook.LastEntry()
		assert.Equal(t, logrus.InfoLevel, entry.Level)
		assert.Equal(t, "test message", entry.Message)
		assert.Equal(t, "bar", entry.Data["foo"])
		hook.Reset()
	})

	t.Run("Error", func(t *testing.T) {
		testErr := errors.New("something went wrong")
		adapter.Error(ctx, "error occurred", testErr, snake.Field{Key: "user_id", Value: 123})

		assert.Equal(t, 1, len(hook.Entries))
		entry := hook.LastEntry()
		assert.Equal(t, logrus.ErrorLevel, entry.Level)
		assert.Equal(t, "error occurred", entry.Message)
		assert.Equal(t, testErr, entry.Data[logrus.ErrorKey])
		assert.Equal(t, 123, entry.Data["user_id"])
		hook.Reset()
	})

	t.Run("With", func(t *testing.T) {
		loggerWith := adapter.With(snake.Field{Key: "component", Value: "api"})
		loggerWith.Info(ctx, "sub log", snake.Field{Key: "latency", Value: "10ms"})

		assert.Equal(t, 1, len(hook.Entries))
		entry := hook.LastEntry()
		assert.Equal(t, "sub log", entry.Message)
		assert.Equal(t, "api", entry.Data["component"])
		assert.Equal(t, "10ms", entry.Data["latency"])
		hook.Reset()
	})
}
