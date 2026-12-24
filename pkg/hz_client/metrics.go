package hz_client

import (
	"context"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

var requestDuration = func() metric.Float64Histogram {
	meter := otel.Meter("github.com/ctfloyd/hazelmere-commons/hz_client")
	histogram, _ := meter.Float64Histogram(
		"hazelmere.http_client.request.duration",
		metric.WithUnit("ms"),
		metric.WithDescription("Duration of an outbound HTTP request made through hz_client.HttpClient."),
	)
	return histogram
}()

func recordRequest(request *http.Request, statusCode int, outcome string, start time.Time) {
	attrs := metric.WithAttributes(
		attribute.String("http.request.method", request.Method),
		attribute.String("server.address", request.URL.Host),
		attribute.String("outcome", outcome),
		attribute.Int("http.response.status_code", statusCode),
	)

	requestDuration.Record(context.Background(), float64(time.Since(start).Milliseconds()), attrs)
}
