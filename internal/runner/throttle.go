package runner

import (
	"context"
	"runtime"
	"sync"

	"github.com/google/uuid"
)

// Throttle bounds concurrent runs: global in total, per user. Runs wait
// for a free slot; a cancelled context aborts the wait. Zero values
// default the global cap to NumCPU and the per-user cap to 1.
type Throttle struct {
	Global int
	Per    int
	Inner  Runner

	global chan struct{}
	mu     sync.Mutex
	per    map[uuid.UUID]chan struct{}
}

func NewThrottle(global, per int, inner Runner) *Throttle {
	if global <= 0 {
		global = runtime.NumCPU()
	}
	if per <= 0 {
		per = 1
	}
	return &Throttle{
		Global: global,
		Per:    per,
		Inner:  inner,
		global: make(chan struct{}, global),
		per:    map[uuid.UUID]chan struct{}{},
	}
}

var _ Runner = (*Throttle)(nil)

func (t *Throttle) Run(ctx context.Context, userID uuid.UUID, code, testCode string) (Result, error) {
	select {
	case t.global <- struct{}{}:
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}
	defer func() { <-t.global }()

	select {
	case t.userSlot(userID) <- struct{}{}:
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}
	defer func() { <-t.userSlot(userID) }()

	return t.Inner.Run(ctx, userID, code, testCode)
}

func (t *Throttle) userSlot(userID uuid.UUID) chan struct{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.per[userID] == nil {
		t.per[userID] = make(chan struct{}, t.Per)
	}
	return t.per[userID]
}
