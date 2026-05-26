package concurrent

import (
	"context"
	"sync"
)

// TimeoutCond is a sync.Cond  improve for support wait timeout.
type TimeoutCond struct {
	hasWaiters uint64
	L          sync.Locker
	signal     chan int
	condL      sync.RWMutex
}

// NewTimeoutCond return a new TimeoutCond
func NewTimeoutCond(l sync.Locker) *TimeoutCond { _ = "STUB: not implemented"; return nil }

func (cond *TimeoutCond) addWaiter() { _ = "STUB: not implemented"; return }

func (cond *TimeoutCond) removeWaiter() {
	_ = "STUB: not implemented"
	// Decrement. See notes here: https://godoc.org/sync/atomic#AddUint64
	return
}

// HasWaiters queries whether any goroutine are waiting on this condition
func (cond *TimeoutCond) HasWaiters() bool { _ = "STUB: not implemented"; return false }

// Wait waits for a signal, or for the context do be done. Returns true if signaled.
func (cond *TimeoutCond) Wait(ctx context.Context) bool { _ = "STUB: not implemented"; return false }

//copy signal in lock, avoid data race with Interrupt

//wait should unlock mutex,  if not will cause deadlock

// Signal wakes one goroutine waiting on c, if there is any.
func (cond *TimeoutCond) Signal() { _ = "STUB: not implemented"; return }

// Interrupt goroutine wait on this TimeoutCond
func (cond *TimeoutCond) Interrupt() { _ = "STUB: not implemented"; return }
