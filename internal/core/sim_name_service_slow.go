package core

import (
	"context"
	"sync"
	"time"
)

func (s *Simulation) NameServiceSlow(ctx context.Context) {
	ctx, root := s.t.trace.StartHTTPServerSpan(ctx)
	defer root.End()
	slow := withProbability(0.2)
	start := time.Now()

	s.recordServerStart(ctx)
	ctx, generationSpan := s.startResponseGeneration(ctx)
	defer generationSpan.End()

	var nameLatency latencyProfile
	if slow {
		nameLatency = latencyProfile{
			Min: 250 * time.Millisecond,
			Max: 500 * time.Millisecond,
		}
	} else {
		nameLatency = s.defaultNameLatency
	}

	var wg sync.WaitGroup
	s.callNameService(ctx, &wg, withLatency(nameLatency))
	s.callJokeService(ctx, &wg)
	wg.Wait()

	s.doPostProcessing(ctx)
	s.recordServerEnd(ctx, 200, start)
}
