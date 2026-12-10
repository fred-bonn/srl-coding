package runner

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

type countingRunner struct {
	concurrency atomic.Int32
	max         atomic.Int32
	sleep       time.Duration
}

func (c *countingRunner) Run(ctx context.Context, userID uuid.UUID, code, testCode string) (Result, error) {
	current := c.concurrency.Add(1)
	for {
		max := c.max.Load()
		if current <= max || c.max.CompareAndSwap(max, current) {
			break
		}
	}
	time.Sleep(c.sleep)
	c.concurrency.Add(-1)
	return Result{Passed: true}, nil
}

func TestThrottleGlobalCap(t *testing.T) {
	inner := &countingRunner{sleep: 50 * time.Millisecond}
	throttle := NewThrottle(2, 0, inner)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := throttle.Run(context.Background(), uuid.New(), "", ""); err != nil {
				t.Errorf("run: %v", err)
			}
		}()
	}
	wg.Wait()

	if got := inner.max.Load(); got > 2 {
		t.Fatalf("observed %d concurrent runs, cap is 2", got)
	}
}

func TestThrottlePerUserCap(t *testing.T) {
	inner := &countingRunner{sleep: 50 * time.Millisecond}
	throttle := NewThrottle(8, 1, inner)

	user := uuid.New()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := throttle.Run(context.Background(), user, "", ""); err != nil {
				t.Errorf("run: %v", err)
			}
		}()
	}
	wg.Wait()

	if got := inner.max.Load(); got != 1 {
		t.Fatalf("observed %d concurrent runs for one user, cap is 1", got)
	}
}

type blockingRunner struct {
	started atomic.Bool
}

func (b *blockingRunner) Run(ctx context.Context, userID uuid.UUID, code, testCode string) (Result, error) {
	b.started.Store(true)
	<-ctx.Done()
	return Result{}, ctx.Err()
}

func TestThrottleRespectsCancellation(t *testing.T) {
	inner := &blockingRunner{}
	throttle := NewThrottle(1, 1, inner)

	occupy, cancelOccupy := context.WithCancel(context.Background())
	defer cancelOccupy()
	go func() {
		throttle.Run(occupy, uuid.New(), "", "")
	}()
	for !inner.started.Load() {
		time.Sleep(time.Millisecond)
	}

	waiting, cancelWaiting := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancelWaiting()
	if _, err := throttle.Run(waiting, uuid.New(), "", ""); err == nil {
		t.Fatal("expected cancellation while waiting for a slot")
	}
}
