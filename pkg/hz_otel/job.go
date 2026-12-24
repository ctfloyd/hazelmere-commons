package hz_otel

import (
	"context"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type JobMonitor struct {
	runs        metric.Int64Counter
	duration    metric.Float64Histogram
	lastSuccess sync.Map
}

func NewJobMonitor(meterName string) *JobMonitor {
	meter := otel.Meter(meterName)

	runs, _ := meter.Int64Counter(
		"hazelmere.job.runs",
		metric.WithDescription("Count of scheduled job executions, labelled by job and outcome."),
	)
	duration, _ := meter.Float64Histogram(
		"hazelmere.job.duration",
		metric.WithUnit("ms"),
		metric.WithDescription("Duration of a scheduled job execution."),
	)

	jm := &JobMonitor{runs: runs, duration: duration}

	_, _ = meter.Int64ObservableGauge(
		"hazelmere.job.last_success_timestamp",
		metric.WithDescription("Unix timestamp, in seconds, of the last successful run of a scheduled job."),
		metric.WithInt64Callback(jm.observeLastSuccess),
	)

	return jm
}

func (jm *JobMonitor) observeLastSuccess(_ context.Context, observer metric.Int64Observer) error {
	jm.lastSuccess.Range(func(key, value any) bool {
		observer.Observe(value.(int64), metric.WithAttributes(attribute.String("job_name", key.(string))))
		return true
	})
	return nil
}

func (jm *JobMonitor) Wrap(jobName string, fn func() error) func() {
	return func() {
		start := time.Now()
		outcome := "error"
		var panicValue any

		func() {
			defer func() {
				panicValue = recover()
			}()

			if err := fn(); err == nil {
				outcome = "success"
			}
		}()

		if panicValue != nil {
			outcome = "panic"
		}

		attrs := metric.WithAttributes(attribute.String("job_name", jobName), attribute.String("outcome", outcome))
		jm.runs.Add(context.Background(), 1, attrs)
		jm.duration.Record(context.Background(), float64(time.Since(start).Milliseconds()), attrs)

		if outcome == "success" {
			jm.lastSuccess.Store(jobName, time.Now().Unix())
		}

		if panicValue != nil {
			panic(panicValue)
		}
	}
}
