package core

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/trace"
)

type Telemetry struct {
	log    logger
	metric metrics
	trace  tracer
}

type TelemetryConfig struct {
	Endpoint string
}

type logger interface {
	ServerRequestError(ctx context.Context, method, route string, err error)
	NameServiceError(ctx context.Context, err error)
	JokeServiceError(ctx context.Context, err error)
}

type metrics interface {
	HTTPServerRequestDuration(ctx context.Context, statusCode int, durationMs int64)
	HTTPServerRequestBodySize(ctx context.Context, sizeBytes int64)
	HTTPServerResponseBodySize(ctx context.Context, sizeBytes int64)
	HTTPServerActiveRequests(ctx context.Context, delta int)
	HTTPServerResponseStatusCount(ctx context.Context, statusCode int)

	HTTPClientRequestDuration(ctx context.Context, serviceName string, statusCode int, durationMs int64)
	HTTPClientRequestBodySize(ctx context.Context, serviceName string, sizeBytes int64)
	HTTPClientResponseBodySize(ctx context.Context, serviceName string, sizeBytes int64)
	HTTPClientActiveRequests(ctx context.Context, serviceName string, delta int)
	HTTPClientOpenConnections(ctx context.Context, serviceName string, delta int)
	HTTPClientConnectionDuration(ctx context.Context, serviceName string, durationMs int64)
}

type tracer interface {
	StartHTTPServerSpan(ctx context.Context) (context.Context, trace.Span)
	StartRequestParsingSpan(ctx context.Context) (context.Context, trace.Span)
	StartResponseGenerationSpan(ctx context.Context) (context.Context, trace.Span)
	StartNameServiceRequestSpan(ctx context.Context) (context.Context, trace.Span)
	StartJokeServiceRequestSpan(ctx context.Context) (context.Context, trace.Span)
	StartResponsePostProcessingSpan(ctx context.Context) (context.Context, trace.Span)
}

func NewTelemetry(ctx context.Context, cfg TelemetryConfig) (*Telemetry, error) {
	t := &Telemetry{}

	m, err := newMetrics(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("init metrics: %w", err)
	}
	t.metric = m

	tr, err := newTracer(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("init tracer: %w", err)
	}
	t.trace = tr

	l, err := newLogger(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}
	t.log = l

	return t, nil
}

func getTraceAndSpanID(ctx context.Context) (traceID, spanID string) {
	span := trace.SpanFromContext(ctx)
	sc := span.SpanContext()
	return sc.TraceID().String(), sc.SpanID().String()
}
