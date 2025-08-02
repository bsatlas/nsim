package core

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.34.0"
)

type otelMetrics struct {
	service string

	serverDuration            metric.Float64Histogram
	serverRequestBodySize     metric.Int64Histogram
	serverResponseBodySize    metric.Int64Histogram
	serverActiveRequests      metric.Int64UpDownCounter
	serverResponseStatusCount metric.Int64Counter

	clientDuration          metric.Float64Histogram
	clientRequestBodySize   metric.Int64Histogram
	clientResponseBodySize  metric.Int64Histogram
	clientActiveRequests    metric.Int64UpDownCounter
	clientOpenConnections   metric.Int64UpDownCounter
	clientConnectionLatency metric.Float64Histogram
}

func newMetrics(ctx context.Context, cfg TelemetryConfig) (*otelMetrics, error) {
	exporter, err := otlpmetricgrpc.New(ctx,
		otlpmetricgrpc.WithInsecure(),
		otlpmetricgrpc.WithEndpoint(cfg.Endpoint),
	)
	if err != nil {
		return nil, fmt.Errorf("creating metric exporter: %w", err)
	}

	r, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName("norris"),
			attribute.String("environment", "prod"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("creating telemetry resource: %w", err)
	}

	reader := sdkmetric.NewPeriodicReader(
		exporter, sdkmetric.WithInterval(1*time.Second),
	)
	provider := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(reader),
		sdkmetric.WithResource(r),
	)

	meter := provider.Meter("main")
	return &otelMetrics{
		serverDuration:            mustFloat64Histogram(meter, "http.server.request.duration", "ms", "Server request duration"),
		serverRequestBodySize:     mustInt64Histogram(meter, "http.server.request.body.size", "bytes", "Server request body size"),
		serverResponseBodySize:    mustInt64Histogram(meter, "http.server.response.body.size", "bytes", "Server response body size"),
		serverActiveRequests:      mustInt64UpDownCounter(meter, "http.server.active_requests", "Server active requests"),
		serverResponseStatusCount: mustInt64Counter(meter, "http.server.response.status.count", "HTTP status code count"),

		clientDuration:          mustFloat64Histogram(meter, "http.client.request.duration", "ms", "Client request duration"),
		clientRequestBodySize:   mustInt64Histogram(meter, "http.client.request.body.size", "bytes", "Client request body size"),
		clientResponseBodySize:  mustInt64Histogram(meter, "http.client.response.body.size", "bytes", "Client response body size"),
		clientActiveRequests:    mustInt64UpDownCounter(meter, "http.client.active_requests", "Client active requests"),
		clientOpenConnections:   mustInt64UpDownCounter(meter, "http.client.open_connections", "Open TCP connections"),
		clientConnectionLatency: mustFloat64Histogram(meter, "http.client.connection.duration", "ms", "Connection duration"),
	}, nil
}

// Client Metrics
func (o *otelMetrics) HTTPClientRequestBodySize(ctx context.Context, service string, sizeBytes int64) {
	o.clientRequestBodySize.Record(ctx, sizeBytes,
		metric.WithAttributes(
			semconv.ServiceName(service),
		),
	)
}

func (o *otelMetrics) HTTPClientRequestDuration(ctx context.Context, service string, statusCode int, durationMs int64) {
	o.clientDuration.Record(ctx, float64(durationMs),
		metric.WithAttributes(
			semconv.ServiceName(service),
			semconv.HTTPResponseStatusCode(statusCode),
		),
	)
}

func (o *otelMetrics) HTTPClientResponseBodySize(ctx context.Context, service string, sizeBytes int64) {
	o.clientResponseBodySize.Record(ctx, sizeBytes,
		metric.WithAttributes(
			semconv.ServiceName(service),
		),
	)
}

func (o *otelMetrics) HTTPClientActiveRequests(ctx context.Context, service string, delta int) {
	o.clientActiveRequests.Add(ctx, int64(delta),
		metric.WithAttributes(
			semconv.ServiceName(service),
		),
	)
}

func (o *otelMetrics) HTTPClientOpenConnections(ctx context.Context, service string, delta int) {
	o.clientOpenConnections.Add(ctx, int64(delta),
		metric.WithAttributes(
			semconv.ServiceName(service),
		),
	)
}

func (o *otelMetrics) HTTPClientConnectionDuration(ctx context.Context, service string, durationMs int64) {
	o.clientConnectionLatency.Record(ctx, float64(durationMs),
		metric.WithAttributes(
			semconv.ServiceName(service),
		),
	)
}

// Server Metrics
func (o *otelMetrics) HTTPServerRequestBodySize(ctx context.Context, sizeBytes int64) {
	o.serverRequestBodySize.Record(ctx, sizeBytes)
}

func (o *otelMetrics) HTTPServerRequestDuration(ctx context.Context, statusCode int, durationMs int64) {
	o.serverDuration.Record(ctx, float64(durationMs),
		metric.WithAttributes(
			semconv.HTTPResponseStatusCode(statusCode),
		),
	)
}

func (o *otelMetrics) HTTPServerResponseBodySize(ctx context.Context, sizeBytes int64) {
	o.serverResponseBodySize.Record(ctx, sizeBytes)
}

func (o *otelMetrics) HTTPServerResponseStatusCount(ctx context.Context, statusCode int) {
	o.serverResponseStatusCount.Add(ctx, 1,
		metric.WithAttributes(
			semconv.HTTPResponseStatusCode(statusCode),
		),
	)
}

func (o *otelMetrics) HTTPServerActiveRequests(ctx context.Context, delta int) {
	o.serverActiveRequests.Add(ctx, int64(delta))
}

func mustFloat64Histogram(m metric.Meter, name, unit, desc string) metric.Float64Histogram {
	h, err := m.Float64Histogram(name,
		metric.WithUnit(unit),
		metric.WithDescription(desc),
	)
	if err != nil {
		panic(err)
	}
	return h
}

func mustInt64Histogram(m metric.Meter, name, unit, desc string) metric.Int64Histogram {
	h, err := m.Int64Histogram(name,
		metric.WithUnit(unit),
		metric.WithDescription(desc),
	)
	if err != nil {
		panic(err)
	}
	return h
}

func mustInt64UpDownCounter(m metric.Meter, name, desc string) metric.Int64UpDownCounter {
	c, err := m.Int64UpDownCounter(name,
		metric.WithDescription(desc),
	)
	if err != nil {
		panic(err)
	}
	return c
}

func mustInt64Counter(m metric.Meter, name, desc string) metric.Int64Counter {
	c, err := m.Int64Counter(name, metric.WithDescription(desc))
	if err != nil {
		panic(err)
	}
	return c
}
