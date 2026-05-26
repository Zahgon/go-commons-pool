package pool

import (
	"sync"
	"time"

	"github.com/jolestar/go-commons-pool/v2/collections"
)

// PooledObjectState is PooledObjectState enum const
type PooledObjectState int

const (
	// StateIdle in the queue, not in use. default value.
	StateIdle PooledObjectState = iota
	// StateAllocated in use.
	StateAllocated
	// StateEviction in the queue, currently being tested for possible eviction.
	StateEviction
	// StateEvictionReturnToHead not in the queue, currently being tested for possible eviction. An
	// attempt to borrow the object was made while being tested which removed it
	// from the queue. It should be returned to the head of the queue once
	// eviction testing completes.
	StateEvictionReturnToHead
	// StateInvalid failed maintenance (e.g. eviction test or validation) and will be / has
	// been destroyed
	StateInvalid
	// StateAbandoned Deemed abandoned, to be invalidated.
	StateAbandoned
	// StateReturning Returning to the pool
	StateReturning
)

// TrackedUse allows pooled objects to make information available about when
// and how they were used available to the object pool. The object pool may, but
// is not required, to use this information to make more informed decisions when
// determining the state of a pooled object - for instance whether or not the
// object has been abandoned.
type TrackedUse interface {
	// GetLastUsed Get the last time o object was used in ms.
	GetLastUsed() time.Time
}

// PooledObject is the wrapper of origin object that is used to track the additional information,
// such as state, for the pooled objects.
type PooledObject struct {
	// Object must be a pointer
	Object         interface{}
	CreateTime     time.Time
	LastBorrowTime time.Time
	LastReturnTime time.Time
	//init equals CreateTime
	LastUseTime   time.Time
	state         PooledObjectState
	BorrowedCount int32
	lock          sync.Mutex
}

// NewPooledObject return new init PooledObject
func NewPooledObject(object interface{}) *PooledObject { _ = "STUB: not implemented"; return nil }

// GetActiveTime return the time that this object last spent in the the active state
func (o *PooledObject) GetActiveTime() time.Duration {
	_ = "STUB: not implemented"
	// Take copies to avoid concurrent issues
	return *new(time.Duration)
}

// GetIdleTime the time that this object last spend in the the idle state
func (o *PooledObject) GetIdleTime() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// elapsed may be negative if:
// - another goroutine updates lastReturnTime during the calculation window

// GetLastUsedTime return an estimate of the last time this object was used.
func (o *PooledObject) GetLastUsedTime() time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

func (o *PooledObject) doAllocate() bool { _ = "STUB: not implemented"; return false }

//if (logAbandoned) {
//borrowedBy = new AbandonedObjectCreatedException();
//}

// TODO Allocate anyway and ignore eviction test

// TODO if validating and testOnBorrow == true then pre-allocate for
// performance

// Allocate this object
func (o *PooledObject) Allocate() bool { _ = "STUB: not implemented"; return false }

func (o *PooledObject) doDeallocate() bool { _ = "STUB: not implemented"; return false }

//borrowedBy = nil;

// Deallocate this object
func (o *PooledObject) Deallocate() bool { _ = "STUB: not implemented"; return false }

// Invalidate this object
func (o *PooledObject) Invalidate() { _ = "STUB: not implemented"; return }

func (o *PooledObject) invalidate() { _ = "STUB: not implemented"; return }

// GetState return current state of this object
func (o *PooledObject) GetState() PooledObjectState {
	_ = "STUB: not implemented"
	return *new(PooledObjectState)
}

// MarkAbandoned mark this object to Abandoned state
func (o *PooledObject) MarkAbandoned() { _ = "STUB: not implemented"; return }

func (o *PooledObject) markAbandoned() { _ = "STUB: not implemented"; return }

// MarkReturning mark this object to Returning state
func (o *PooledObject) MarkReturning() { _ = "STUB: not implemented"; return }

func (o *PooledObject) markReturning() { _ = "STUB: not implemented"; return }

// StartEvictionTest attempt to place the pooled object in the EVICTION state
func (o *PooledObject) StartEvictionTest() bool { _ = "STUB: not implemented"; return false }

// EndEvictionTest  called to inform the object that the eviction test has ended.
func (o *PooledObject) EndEvictionTest(idleQueue *collections.LinkedBlockingDeque) bool {
	_ = "STUB: not implemented"
	return false
}

// TODO - Should never happen
