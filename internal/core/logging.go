package core

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

type zapLogger struct {
	log     *zap.Logger
	service string
}

func newLogger(ctx context.Context, cfg TelemetryConfig) (*zapLogger, error) {
	z, err := zap.NewProduction()
	if err != nil {
		return nil, fmt.Errorf("initializing logger: %w", err)
	}
	return &zapLogger{
		log:     z,
		service: "norris",
	}, nil
}

// ServerRequestError logs server-side failures.
func (l *zapLogger) ServerRequestError(ctx context.Context, method, route string, err error) {
	traceID, spanID := getTraceAndSpanID(ctx)
	l.log.Error("server request failed",
		zap.String("service", l.service),
		zap.String("method", method),
		zap.String("route", route),
		zap.String("trace_id", traceID),
		zap.String("span_id", spanID),
		zap.String("err", err.Error()),
	)
}

// NameServiceError logs failures from the name-service.
func (l *zapLogger) NameServiceError(ctx context.Context, err error) {
	traceID, spanID := getTraceAndSpanID(ctx)
	l.log.Error("name-service client failure",
		zap.String("service", l.service),
		zap.String("client", "name-service"),
		zap.String("trace_id", traceID),
		zap.String("span_id", spanID),
		zap.String("err", err.Error()),
	)
}

// JokeServiceError logs failures from the joke-service.
func (l *zapLogger) JokeServiceError(ctx context.Context, err error) {
	traceID, spanID := getTraceAndSpanID(ctx)
	l.log.Error("joke-service client failure",
		zap.String("service", l.service),
		zap.String("client", "joke-service"),
		zap.String("trace_id", traceID),
		zap.String("span_id", spanID),
		zap.String("err", err.Error()),
	)
}
