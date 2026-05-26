package pool

import (
	"context"
	"sync"
	"time"

	"github.com/jolestar/go-commons-pool/v2/collections"
	"github.com/jolestar/go-commons-pool/v2/concurrent"
)

type baseErr struct {
	msg string
}

func (err *baseErr) Error() string {
	_ = "STUB: not implemented"

	// IllegalStateErr when use pool in a illegal way, return this err
	return ""
}

type IllegalStateErr struct {
	baseErr
}

// NewIllegalStateErr return new IllegalStateErr
func NewIllegalStateErr(msg string) *IllegalStateErr { _ = "STUB: not implemented"; return nil }

// NoSuchElementErr when no available object in pool, return this err
type NoSuchElementErr struct {
	baseErr
}

// NewNoSuchElementErr return new NoSuchElementErr
func NewNoSuchElementErr(msg string) *NoSuchElementErr { _ = "STUB: not implemented"; return nil }

// ObjectPool is a generic object pool
type ObjectPool struct {
	AbandonedConfig                  *AbandonedConfig
	Config                           *ObjectPoolConfig
	closed                           bool
	closeLock                        sync.Mutex
	evictionLock                     sync.Mutex
	idleObjects                      *collections.LinkedBlockingDeque
	allObjects                       *collections.SyncIdentityMap
	factory                          PooledObjectFactory
	createCount                      concurrent.AtomicInteger
	destroyedByEvictorCount          concurrent.AtomicInteger
	destroyedCount                   concurrent.AtomicInteger
	destroyedByBorrowValidationCount concurrent.AtomicInteger
	evictor                          *time.Ticker
	evictorStopChan                  chan struct{}
	evictorStopWG                    sync.WaitGroup
	evictionIterator                 collections.Iterator
}

// NewObjectPool return new ObjectPool, init with PooledObjectFactory and ObjectPoolConfig
func NewObjectPool(ctx context.Context, factory PooledObjectFactory, config *ObjectPoolConfig) *ObjectPool {
	_ = "STUB: not implemented"
	return nil
}

// NewObjectPoolWithDefaultConfig return new ObjectPool init with PooledObjectFactory and default config
func NewObjectPoolWithDefaultConfig(ctx context.Context, factory PooledObjectFactory) *ObjectPool {
	_ = "STUB: not implemented"
	return nil
}

// NewObjectPoolWithAbandonedConfig return new ObjectPool init with PooledObjectFactory, ObjectPoolConfig, and AbandonedConfig
func NewObjectPoolWithAbandonedConfig(ctx context.Context, factory PooledObjectFactory, config *ObjectPoolConfig, abandonedConfig *AbandonedConfig) *ObjectPool {
	_ = "STUB: not implemented"
	return nil
}

// AddObject create an object using the PooledObjectFactory factory, passivate it, and then place it in
// the idle object pool. AddObject is useful for "pre-loading"
// a pool with idle objects. (Optional operation).
func (pool *ObjectPool) AddObject(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (pool *ObjectPool) addIdleObject(ctx context.Context, p *PooledObject) error {
	_ = "STUB: not implemented"
	return nil
}

// BorrowObject obtains an instance from pool.
// Instances returned from pool method will have been either newly created
// with PooledObjectFactory.MakeObject or will be a previously
// idle object and have been activated with
// PooledObjectFactory.ActivateObject and then validated with
// PooledObjectFactory.ValidateObject.
// If the pool is full (based on the number of objects in the pool and the
// value of the MaxTotal configuration field), this method will block until
// an object is returned to the pool or the context is done.
//
// By contract, clients must return the borrowed instance
// using ReturnObject, InvalidateObject
func (pool *ObjectPool) BorrowObject(ctx context.Context) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil

	// GetNumIdle return the number of instances currently idle in pool. This may be
	// considered an approximation of the number of objects that can be
	// BorrowObject borrowed without creating any new instances.
}

func (pool *ObjectPool) GetNumIdle() int { _ = "STUB: not implemented"; return 0 }

// GetNumActive return the number of instances currently borrowed from pool.
func (pool *ObjectPool) GetNumActive() int { _ = "STUB: not implemented"; return 0 }

// GetDestroyedCount return destroyed object count of this pool
func (pool *ObjectPool) GetDestroyedCount() int { _ = "STUB: not implemented"; return 0 }

// GetDestroyedByBorrowValidationCount return destroyed object count when borrow validation
func (pool *ObjectPool) GetDestroyedByBorrowValidationCount() int {
	_ = "STUB: not implemented"
	return 0
}

func (pool *ObjectPool) removeAbandoned(ctx context.Context, config *AbandonedConfig) {
	_ = "STUB: not implemented"
	// Generate a list of abandoned objects to remove
	return
}

// Now remove the abandoned objects

//if (config.getLogAbandoned()) {
//pooledObject.printStackTrace(ac.getLogWriter());
//}

func (pool *ObjectPool) create(ctx context.Context) (*PooledObject, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//	ac := pool.abandonedConfig;
//	if (ac != null && ac.getLogAbandoned()) {
//		p.setLogAbandoned(true);
//	}

func (pool *ObjectPool) destroy(ctx context.Context, toDestroy *PooledObject) {
	_ = "STUB: not implemented"
	return
}

func (pool *ObjectPool) doDestroy(ctx context.Context, toDestroy *PooledObject, inLock bool) {
	_ = "STUB: not implemented"
	//golang has not recursive lock, so ...
	return
}

func (pool *ObjectPool) updateStatsBorrow(object *PooledObject, time time.Duration) {
	_ = "STUB: not implemented"
	//TODO
	return
}

func (pool *ObjectPool) updateStatsReturn(activeTime time.Duration) {
	_ = "STUB: not implemented"
	//TODO
	//returnedCount.incrementAndGet();
	//activeTimes.add(activeTime);
	return
}

func (pool *ObjectPool) borrowObject(ctx context.Context) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Get local copy of current config so it is consistent for entire
// method execution

func (pool *ObjectPool) isAbandonedConfig() bool { _ = "STUB: not implemented"; return false }

func (pool *ObjectPool) ensureIdle(ctx context.Context, idleCount int, always bool) {
	_ = "STUB: not implemented"
	return
}

//just ignore create error

// Can't create objects, no reason to think another call to
// create will work. Give up.

// Pool closed while object was being added to idle objects.
// Make sure the returned object is destroyed rather than left
// in the idle object pool (which would effectively be a leak)

// IsClosed return this pool is closed
func (pool *ObjectPool) IsClosed() bool { _ = "STUB: not implemented"; return false }

// ReturnObject return an instance to the pool. By contract, object
// must have been obtained using BorrowObject()
func (pool *ObjectPool) ReturnObject(ctx context.Context, object interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// Object was abandoned and removed

//use unlock method markReturning() not MarkReturning
// because go lock is not recursive
// Keep from being marked abandoned

// swallowException(e);

//swallowException(e1);

// swallowException(e);

// Pool closed while object was being added to idle objects.
// Make sure the returned object is destroyed rather than left
// in the idle object pool (which would effectively be a leak)

// Clear clears any objects sitting idle in the pool, releasing any associated
// resources (optional operation). Idle objects cleared must be
// PooledObjectFactory.DestroyObject(PooledObject) .
func (pool *ObjectPool) Clear(ctx context.Context) { _ = "STUB: not implemented"; return }

// InvalidateObject invalidates an object from the pool.
// By contract, object must have been obtained
// using BorrowObject.
// This method should be used when an object that has been borrowed is
// determined (due to an exception or other problem) to be invalid.
func (pool *ObjectPool) InvalidateObject(ctx context.Context, object interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

// Close pool, and free any resources associated with it.
func (pool *ObjectPool) Close(ctx context.Context) { _ = "STUB: not implemented"; return }

// Stop the evictor before the pool is closed since evict() calls
// assertOpen()

// This clear removes any idle objects

// Release any goroutines that were waiting for an object

// StartEvictor start background evictor goroutine, pool.Config.TimeBetweenEvictionRuns must a positive number.
// if ObjectPool.Config.TimeBetweenEvictionRuns change, should call pool method to let it to take effect.
func (pool *ObjectPool) StartEvictor() { _ = "STUB: not implemented"; return }

func (pool *ObjectPool) startEvictor(delay time.Duration) { _ = "STUB: not implemented"; return }

//Ensure old evictor goroutine quit, only one evictor goroutine at same time, then set evictor to nil.

func (pool *ObjectPool) getEvictionPolicy() EvictionPolicy {
	_ = "STUB: not implemented"
	return *new(EvictionPolicy)
}

func (pool *ObjectPool) getNumTests() int { _ = "STUB: not implemented"; return 0 }

// idleIterator return pool idleObjects iterator
func (pool *ObjectPool) idleIterator() collections.Iterator {
	_ = "STUB: not implemented"
	return *new(collections.Iterator)
}

func (pool *ObjectPool) getMinIdle() int { _ = "STUB: not implemented"; return 0 }

func (pool *ObjectPool) evict(ctx context.Context) { _ = "STUB: not implemented"; return }

// Pool exhausted, nothing to do here

// Object was borrowed in another goroutine
// Don't count pool as an eviction test so reduce i;

// Object was borrowed in another goroutine
// Don't count pool as an eviction test so reduce i;

// User provided eviction policy could throw all sorts of
// crazy exceptions. Protect against such an exception
// killing the eviction goroutine.

// TODO - May need to add code here once additional
// states are used

func (pool *ObjectPool) getClose() bool { _ = "STUB: not implemented"; return false }

// in java commons pool, closed is volatile, golang has not volatile, so use mutex to avoid data race

func (pool *ObjectPool) setClose(closed bool) { _ = "STUB: not implemented"; return }

func (pool *ObjectPool) ensureMinIdle(ctx context.Context) { _ = "STUB: not implemented"; return }

// PreparePool Tries to ensure that {@link #getMinIdle()} idle instances are available
// in the pool.
func (pool *ObjectPool) PreparePool(ctx context.Context) { _ = "STUB: not implemented"; return }

// Prefill is util func for pre fill pool object
func Prefill(ctx context.Context, pool *ObjectPool, count int) { _ = "STUB: not implemented"; return }
