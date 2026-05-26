package concurrent

// AtomicInteger is a int32 wrapper fo atomic
type AtomicInteger int32

// IncrementAndGet increment wrapped int32 with 1 and return new value.
func (i *AtomicInteger) IncrementAndGet() int32 { _ = "STUB: not implemented"; return 0 }

// GetAndIncrement increment wrapped int32 with 1 and return old value.
func (i *AtomicInteger) GetAndIncrement() int32 { _ = "STUB: not implemented"; return 0 }

// DecrementAndGet decrement wrapped int32 with 1 and return new value.
func (i *AtomicInteger) DecrementAndGet() int32 { _ = "STUB: not implemented"; return 0 }

// GetAndDecrement decrement wrapped int32 with 1 and return old value.
func (i *AtomicInteger) GetAndDecrement() int32 { _ = "STUB: not implemented"; return 0 }

// Get current value
func (i *AtomicInteger) Get() int32 { _ = "STUB: not implemented"; return 0 }
