package sync

import (
	"context"
	"time"
)

type Scheduler struct {
	engine   *Engine
	interval time.Duration
	stopCh   chan struct{}
	doneCh   chan struct{}
}

func NewScheduler(engine *Engine, interval time.Duration) *Scheduler {
	return &Scheduler{
		engine:   engine,
		interval: interval,
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	go s.run(ctx)
}

func (s *Scheduler) run(ctx context.Context) {
	defer close(s.doneCh)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-ticker.C:
			results, err := s.engine.SyncAll(ctx)
			if err != nil {
				continue
			}
			for connID, result := range results {
				if result == nil {
					continue
				}
				_ = connID
				_ = result
			}
		}
	}
}

func (s *Scheduler) Stop() {
	close(s.stopCh)
	<-s.doneCh
}
