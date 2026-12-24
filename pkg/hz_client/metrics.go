package hz_client

import (
	"context"
	"net/http"
	"regexp"
	"strings"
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

var (
	uuidSegmentPattern    = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	numericSegmentPattern = regexp.MustCompile(`^[0-9]+$`)
	modeSegmentPattern    = regexp.MustCompile(`^m=.+$`)
)

// httpRouteFromPath derives a bounded-cardinality route label from a request
// path by collapsing path segments that would otherwise create one series
// per id: UUIDs become "{id}", purely numeric segments become "{n}", and the
// OSRS hiscore mode selector ("m=<mode>") becomes "m={mode}". Every other
// segment is left as-is.
func httpRouteFromPath(path string) string {
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		switch {
		case segment == "":
			continue
		case uuidSegmentPattern.MatchString(segment):
			segments[i] = "{id}"
		case numericSegmentPattern.MatchString(segment):
			segments[i] = "{n}"
		case modeSegmentPattern.MatchString(segment):
			segments[i] = "m={mode}"
		}
	}
	return strings.Join(segments, "/")
}

func recordRequest(request *http.Request, statusCode int, outcome string, start time.Time) {
	attrs := metric.WithAttributes(
		attribute.String("http.request.method", request.Method),
		attribute.String("server.address", request.URL.Host),
		attribute.String("outcome", outcome),
		attribute.Int("http.response.status_code", statusCode),
		attribute.String("http.route", httpRouteFromPath(request.URL.Path)),
	)

	requestDuration.Record(context.Background(), float64(time.Since(start).Milliseconds()), attrs)
}
