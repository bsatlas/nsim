package core

import (
	"context"
	"math/rand"
	"sync"
	"time"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/ratelimit"
)

type Simulation struct {
	t                    *Telemetry
	defaultNameLatency   latencyProfile
	defaultJokeLatency   latencyProfile
	defaultRenderLatency latencyProfile
}

func NewSimulation(t *Telemetry) *Simulation {
	return &Simulation{
		t: t,

		defaultNameLatency: latencyProfile{
			Min: 20 * time.Millisecond,
			Max: 45 * time.Millisecond,
		},

		defaultJokeLatency: latencyProfile{
			Min: 50 * time.Millisecond,
			Max: 120 * time.Millisecond,
		},

		defaultRenderLatency: latencyProfile{
			Min: 15 * time.Millisecond,
			Max: 25 * time.Millisecond,
		},
	}
}

type SimulationConfig struct {
	RPS            int
	SimulationFunc func(context.Context)
}

type latencyProfile struct {
	Min time.Duration
	Max time.Duration
}

func (lp latencyProfile) sample() time.Duration {
	if lp.Min >= lp.Max {
		return lp.Min
	}
	return lp.Min + time.Duration(rand.Int63n(int64(lp.Max-lp.Min)))
}

func withProbability(p float64) bool {
	return rand.Float64() < p
}

func randomBytes(min, max int64) int64 {
	if min >= max {
		return min
	}
	return min + rand.Int63n(max-min)
}

func (s *Simulation) Run(ctx context.Context, cfg *SimulationConfig) {
	if cfg.RPS <= 0 {
		cfg.RPS = 1
	}

	allowance := ratelimit.New(cfg.RPS)

	for {
		select {
		case <-ctx.Done():
			return
		default:
			allowance.Take()
			go cfg.SimulationFunc(ctx)
		}
	}
}

type remoteCallProfile struct {
	service      string
	latency      time.Duration
	requestSize  int64
	responseSize int64

	statusCode int
	failErr    error
}

type callOption func(*remoteCallProfile)

func withLatency(lp latencyProfile) callOption {
	return func(p *remoteCallProfile) {
		p.latency = lp.sample()
	}
}

func withFailure(status int, err error) callOption {
	return func(p *remoteCallProfile) {
		p.statusCode = status
		p.failErr = err
	}
}


func withRequestSize(min, max int64) callOption {
	return func(p *remoteCallProfile) {
		p.requestSize = randomBytes(min, max)
	}
}

func withResponseSize(min, max int64) callOption {
	return func(p *remoteCallProfile) {
		p.responseSize = randomBytes(min, max)
	}
}

type postOption func(*latencyProfile)

func withPostLatency(lp latencyProfile) postOption {
	return func(p *latencyProfile) {
		*p = lp
	}
}

func (s *Simulation) doPostProcessing(ctx context.Context, opts ...postOption) {
	lp := s.defaultRenderLatency
	for _, opt := range opts {
		opt(&lp)
	}

	_, span := s.t.trace.StartResponsePostProcessingSpan(ctx)
	defer span.End()

	time.Sleep(lp.sample())
}

func (s *Simulation) callNameService(ctx context.Context, wg *sync.WaitGroup, opts ...callOption) {
	wg.Add(1)
	go func() {
		defer wg.Done()

		childCtx, span := s.t.trace.StartNameServiceRequestSpan(ctx)
		defer span.End()

		p := remoteCallProfile{
			service:      "name-service",
			latency:      s.defaultNameLatency.sample(),
			requestSize:  randomBytes(32, 64),
			responseSize: randomBytes(256, 512),
		}
		for _, opt := range opts {
			opt(&p)
		}

		s.remoteCall(childCtx, p)
	}()
}

func (s *Simulation) callJokeService(ctx context.Context, wg *sync.WaitGroup, opts ...callOption) {
	wg.Add(1)
	go func() {
		defer wg.Done()

		childCtx, span := s.t.trace.StartJokeServiceRequestSpan(ctx)
		defer span.End()

		p := remoteCallProfile{
			service:      "joke-service",
			latency:      s.defaultJokeLatency.sample(),
			requestSize:  randomBytes(16, 48),
			responseSize: randomBytes(512, 1024),
		}
		for _, opt := range opts {
			opt(&p)
		}

		s.remoteCall(childCtx, p)
	}()
}

func (s *Simulation) remoteCall(ctx context.Context, p remoteCallProfile) {

	s.t.metric.HTTPClientActiveRequests(ctx, p.service, 1)
	s.t.metric.HTTPClientOpenConnections(ctx, p.service, 1)

	time.Sleep(p.latency)

	s.t.metric.HTTPClientActiveRequests(ctx, p.service, -1)
	s.t.metric.HTTPClientOpenConnections(ctx, p.service, -1)

	latencyMs := p.latency.Milliseconds()
	s.t.metric.HTTPClientRequestDuration(ctx, p.service, 200, latencyMs)
	s.t.metric.HTTPClientRequestBodySize(ctx, p.service, p.requestSize)
	s.t.metric.HTTPClientResponseBodySize(ctx, p.service, p.responseSize)
	s.t.metric.HTTPClientConnectionDuration(ctx, p.service, latencyMs)
}

func (s *Simulation) recordServerStart(ctx context.Context) {
	s.t.metric.HTTPServerActiveRequests(ctx, 1)
	s.t.metric.HTTPServerRequestBodySize(ctx, randomBytes(64, 128))
}

func (s *Simulation) recordServerEnd(ctx context.Context, statusCode int, started time.Time) {
	latency := time.Since(started)
	s.t.metric.HTTPServerResponseBodySize(ctx, randomBytes(512, 1024))
	s.t.metric.HTTPServerRequestDuration(ctx, statusCode, latency.Milliseconds())
	s.t.metric.HTTPServerResponseStatusCount(ctx, statusCode)
	s.t.metric.HTTPServerActiveRequests(ctx, -1)
}

func (s *Simulation) startResponseGeneration(ctx context.Context) (context.Context, trace.Span) {
	return s.t.trace.StartResponseGenerationSpan(ctx)
}
