package service

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	localConstant "github.com/rendau/tiny/internal/service/apikeytouch/service/constant"
)

type event struct {
	id int64
	at time.Time
}

type Service struct {
	apiKeyService apiKeyServiceI
	minInterval   time.Duration
	now           func() time.Time

	mu   sync.Mutex
	seen map[int64]time.Time

	events chan event
	wg     sync.WaitGroup
}

func New(apiKeyService apiKeyServiceI) *Service {
	return &Service{
		apiKeyService: apiKeyService,
		minInterval:   localConstant.MinInterval,
		now:           time.Now,
		seen:          make(map[int64]time.Time),
		events:        make(chan event, localConstant.QueueSize),
	}
}

func (s *Service) Used(id int64, lastUsedAt *time.Time) {
	now := s.now()
	if lastUsedAt != nil && now.Sub(*lastUsedAt) < s.minInterval {
		return
	}

	s.mu.Lock()
	if prev, ok := s.seen[id]; ok && now.Sub(prev) < s.minInterval {
		s.mu.Unlock()
		return
	}

	var queued bool
	select {
	case s.events <- event{id: id, at: now}:
		s.seen[id] = now
		queued = true
	default:
	}
	s.mu.Unlock()

	if !queued {
		slog.Warn("api key touch: queue is full, event dropped", "id", id)
	}
}

func (s *Service) Start(ctx context.Context) {
	s.wg.Go(func() {
		for {
			select {
			case <-ctx.Done():
				return
			case e := <-s.events:
				s.handle(ctx, e)
			}
		}
	})
}

func (s *Service) Wait() {
	s.wg.Wait()
}

func (s *Service) handle(ctx context.Context, e event) {
	callCtx, cancel := context.WithTimeout(ctx, localConstant.TouchTimeout)
	defer cancel()

	if err := s.apiKeyService.TouchLastUsed(callCtx, e.id, e.at, s.minInterval); err != nil {
		s.mu.Lock()
		if prev, ok := s.seen[e.id]; ok && prev.Equal(e.at) {
			delete(s.seen, e.id)
		}
		s.mu.Unlock()

		if ctx.Err() != nil && !errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return
		}
		slog.Error("api key touch: update failed", "error", err, "id", e.id)
	}
}
