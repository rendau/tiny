package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubTouchSvc struct {
	mu    sync.Mutex
	calls []int64
	err   error
	done  chan int64
}

func (s *stubTouchSvc) TouchLastUsed(_ context.Context, id int64, _ time.Time, _ time.Duration) error {
	s.mu.Lock()
	s.calls = append(s.calls, id)
	err := s.err
	s.mu.Unlock()
	if s.done != nil {
		s.done <- id
	}
	return err
}

func (s *stubTouchSvc) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

func TestUsedThrottlingAndRetryOnError(t *testing.T) {
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	var clockMu sync.Mutex
	stub := &stubTouchSvc{done: make(chan int64, 10)}

	svc := New(stub)
	svc.minInterval = time.Minute
	svc.now = func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	}

	ctx, cancel := context.WithCancel(context.Background())
	svc.Start(ctx)
	t.Cleanup(func() {
		cancel()
		svc.Wait()
	})

	// свежее lastUsedAt из БД — в очередь не попадает
	recent := now.Add(-30 * time.Second)
	svc.Used(1, &recent)
	assert.Zero(t, stub.count())

	// nil lastUsedAt — обновляется один раз; повтор в ту же минуту отсекается в памяти
	svc.Used(1, nil)
	svc.Used(1, nil)
	require.Equal(t, int64(1), <-stub.done)
	assert.Equal(t, 1, stub.count())

	// прошла минута — при сбое БД отметка сбрасывается, следующий запрос повторяет попытку
	clockMu.Lock()
	now = now.Add(time.Minute)
	clockMu.Unlock()

	stub.mu.Lock()
	stub.err = errors.New("temporary db error")
	stub.mu.Unlock()

	svc.Used(1, nil)
	require.Equal(t, int64(1), <-stub.done)

	require.Eventually(t, func() bool {
		svc.mu.Lock()
		defer svc.mu.Unlock()
		_, ok := svc.seen[1]
		return !ok
	}, time.Second, 5*time.Millisecond)

	stub.mu.Lock()
	stub.err = nil
	stub.mu.Unlock()

	svc.Used(1, nil)
	require.Equal(t, int64(1), <-stub.done)
	assert.Equal(t, 3, stub.count())
}
