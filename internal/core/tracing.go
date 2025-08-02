package core

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.34.0"
	"go.opentelemetry.io/otel/trace"
)

type otelTracer struct {
	tracer  trace.Tracer
	service string
}

func newTracer(ctx context.Context, cfg TelemetryConfig) (*otelTracer, error) {
	traceExporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithInsecure(),
		otlptracegrpc.WithEndpoint(cfg.Endpoint),
	)
	if err != nil {
		return nil, fmt.Errorf("creating trace exporter: %w", err)
	}

	r, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName("norris"),
			attribute.String("environment", "prod"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("creating trace resource: %w", err)
	}

	traceProvider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExporter),
		sdktrace.WithResource(r),
	)

	otel.SetTracerProvider(traceProvider)

	return &otelTracer{
		tracer:  otel.Tracer("sim.norris.tracer"),
		service: "norris",
	}, nil
}

func (t *otelTracer) StartHTTPServerSpan(ctx context.Context) (context.Context, trace.Span) {
	route := "/joke"
	return t.tracer.Start(ctx, "HTTP GET "+route,
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(
			semconv.ServiceName(t.service),
			semconv.HTTPRoute(route),
			attribute.String("http.method", "GET"),
			attribute.String("url.scheme", "http"),
		),
	)
}

func (t *otelTracer) StartRequestParsingSpan(ctx context.Context) (context.Context, trace.Span) {
	return t.tracer.Start(ctx, "Parse Request",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			semconv.ServiceName(t.service),
		),
	)
}

func (t *otelTracer) StartResponseGenerationSpan(ctx context.Context) (context.Context, trace.Span) {
	return t.tracer.Start(ctx, "Generate Joke Response",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			semconv.ServiceName(t.service),
		),
	)
}

func (t *otelTracer) StartNameServiceRequestSpan(ctx context.Context) (context.Context, trace.Span) {
	return t.tracer.Start(ctx, "GET randomuser.me /api/",
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			semconv.ServiceName(t.service),
			semconv.PeerService("randomuser.me"),
			attribute.String("http.method", "GET"),
			attribute.String("url.full", "https://randomuser.me/api/"),
			attribute.String("http.route", "/api/"),
			attribute.String("server.address", "randomuser.me"),
			attribute.Int("server.port", 443),
			attribute.String("network.protocol.name", "http"),
			attribute.String("network.protocol.version", "1.1"),
			attribute.String("network.transport", "tcp"),
		),
	)
}

func (t *otelTracer) StartJokeServiceRequestSpan(ctx context.Context) (context.Context, trace.Span) {
	return t.tracer.Start(ctx, "GET chucknorris.io /jokes/random",
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			semconv.ServiceName(t.service),
			semconv.PeerService("chucknorris.io"),
			attribute.String("http.method", "GET"),
			attribute.String("url.full", "https://api.chucknorris.io/jokes/random"),
			attribute.String("http.route", "/jokes/random"),
			attribute.String("server.address", "api.chucknorris.io"),
			attribute.Int("server.port", 443),
			attribute.String("network.protocol.name", "http"),
			attribute.String("network.protocol.version", "1.1"),
			attribute.String("network.transport", "tcp"),
		),
	)
}

func (t *otelTracer) StartResponsePostProcessingSpan(ctx context.Context) (context.Context, trace.Span) {
	return t.tracer.Start(ctx, "Post-process Joke",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			semconv.ServiceName(t.service),
		),
	)
}
