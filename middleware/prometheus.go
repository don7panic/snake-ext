package middleware

import (
	"context"
	"time"

	"github.com/don7panic/snake"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	taskDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "snake",
			Subsystem: "task",
			Name:      "duration_seconds",
			Help:      "Duration of snake tasks execution",
			Buckets:   prometheus.DefBuckets,
		},
		[]string{"task_id", "status"},
	)

	taskInflight = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "snake",
			Subsystem: "task",
			Name:      "inflight",
			Help:      "Number of inflight snake tasks",
		},
		[]string{"task_id"},
	)
)

func init() {
	// Register metrics with the global prometheus registry
	prometheus.MustRegister(taskDuration)
	prometheus.MustRegister(taskInflight)
}

// Middleware returns a snake.HandlerFunc that records metrics for tasks.
func Middleware() snake.HandlerFunc {
	return func(c context.Context, ctx *snake.Context) error {
		taskID := ctx.TaskID()

		// Track inflight tasks
		taskInflight.WithLabelValues(taskID).Inc()
		defer taskInflight.WithLabelValues(taskID).Dec()

		start := time.Now()

		// Execute the next handler in the chain
		err := ctx.Next(c)

		// Record duration
		duration := time.Since(start).Seconds()
		status := "success"
		if err != nil {
			status = "error"
		}

		taskDuration.WithLabelValues(taskID, status).Observe(duration)

		return err
	}
}
