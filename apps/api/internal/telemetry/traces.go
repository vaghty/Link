// Package telemetry records bounded, non-personal dimensions. It never
// exports a request URI, SQL statement, provider response or error text.
package telemetry

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

var provider atomic.Pointer[sdk.TracerProvider]

func init() { provider.Store(sdk.NewTracerProvider()) }

func Logger() *slog.Logger {
	var output io.Writer = os.Stdout
	if dir := os.Getenv("LINK_LOG_DIR"); dir != "" {
		// Each process gets a distinct stream so replicas don't interleave
		// partial JSON records. Lifecycle and retention belong to the host.
		f, err := os.OpenFile(filepath.Join(dir, uuid.NewString()+".log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0640)
		if err != nil {
			slog.Warn("log volume unavailable, using stdout")
		} else {
			output = io.MultiWriter(os.Stdout, f)
		}
	}
	return slog.New(slog.NewJSONHandler(output, nil)).With("release", os.Getenv("RELEASE_ID"), "service", os.Getenv("OTEL_SERVICE_NAME"))
}

// Tracing uses an explicit endpoint only. Local runs with no collector still
// get trace IDs, without silently sending data to an external destination.
func Tracing() func() {
	service := os.Getenv("OTEL_SERVICE_NAME")
	if service == "" {
		service = "link-api"
	}
	attrs := resource.NewSchemaless(attribute.String("service.name", service), attribute.String("service.version", os.Getenv("RELEASE_ID")))
	options := []sdk.TracerProviderOption{sdk.WithResource(attrs)}
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" {
		export, err := otlptracehttp.New(context.Background(), otlptracehttp.WithTimeout(3*time.Second))
		if err != nil {
			slog.Warn("trace exporter disabled")
		} else {
			options = append(options, sdk.WithBatcher(export))
		}
	}
	p := sdk.NewTracerProvider(options...)
	provider.Store(p)
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := p.Shutdown(ctx); err != nil {
			slog.Warn("trace flush failed")
		}
	}
}

func Start(ctx context.Context, route string) (context.Context, string, func()) {
	ctx, span := provider.Load().Tracer("link").Start(ctx, route, trace.WithSpanKind(trace.SpanKindServer))
	return ctx, span.SpanContext().TraceID().String(), func() { span.End() }
}

// TraceParent persists only the W3C trace context generated inside the API.
// Baggage can include customer attributes so it is never forwarded.
func TraceParent(ctx context.Context) string {
	carrier := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(ctx, carrier)
	return carrier["traceparent"]
}

func Consume(ctx context.Context, topic, parent string) (context.Context, func()) {
	options := []trace.SpanStartOption{trace.WithSpanKind(trace.SpanKindConsumer)}
	input := propagation.TraceContext{}.Extract(context.Background(), propagation.MapCarrier{"traceparent": parent})
	if link := trace.SpanContextFromContext(input); link.IsValid() {
		options = append(options, trace.WithLinks(trace.Link{SpanContext: link}))
	}
	ctx, span := provider.Load().Tracer("link").Start(ctx, topic, options...)
	return ctx, func() { span.End() }
}

type SQLTracer struct{}

func (SQLTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	// A metric scrape or background health probe should not create an orphan
	// span, and SQL arguments can contain mobile numbers or form answers.
	if !trace.SpanFromContext(ctx).IsRecording() {
		return ctx
	}
	next, _ := provider.Load().Tracer("link").Start(ctx, "postgresql.query", trace.WithSpanKind(trace.SpanKindClient))
	return next
}
func (SQLTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, d pgx.TraceQueryEndData) {
	span := trace.SpanFromContext(ctx)
	if !span.IsRecording() {
		return
	}
	tag, _, _ := strings.Cut(d.CommandTag.String(), " ")
	switch tag {
	case "SELECT", "INSERT", "UPDATE", "DELETE", "BEGIN", "COMMIT", "ROLLBACK":
		span.SetAttributes(attribute.String("db.operation.name", tag))
	}
	if d.Err != nil {
		span.SetStatus(codes.Error, "query failed")
	}
	span.End()
}
