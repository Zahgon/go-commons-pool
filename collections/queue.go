package collections

import (
	"context"
	"sync"

	"github.com/jolestar/go-commons-pool/v2/concurrent"
)

// InterruptedErr when deque block method bean interrupted will return this err
type InterruptedErr struct {
}

// NewInterruptedErr return new error instance
func NewInterruptedErr() *InterruptedErr { _ = "STUB: not implemented"; return nil }

func (err *InterruptedErr) Error() string { _ = "STUB: not implemented"; return "" }

// Node is LinkedBlockingDeque's element
type Node struct {

	//The item, or nil if this node has been removed.
	item interface{}

	//One of:
	//- the real predecessor Node
	//- this Node, meaning the predecessor is tail
	//- nil, meaning there is no predecessor
	prev *Node

	//One of:
	//- the real successor Node
	//- this Node, meaning the successor is head
	//- null, meaning there is no successor
	next *Node
}

func newNode(item interface{}, prev *Node, next *Node) *Node { _ = "STUB: not implemented"; return nil }

// LinkedBlockingDeque is a concurrent safe blocking deque
type LinkedBlockingDeque struct {

	//Pointer to first node.
	//Invariant: (first == nil && last == nil) ||
	//            (first.prev == nil && first.item != nil)
	first *Node

	// Pointer to last node.
	// Invariant: (first == null && last == null) ||
	//            (last.next == null && last.item != null)
	last *Node

	// Number of items in the deque
	count int

	// Maximum number of items in the deque
	capacity int

	// Main lock guarding all access
	lock *sync.Mutex

	// Condition for waiting takes
	notEmpty *concurrent.TimeoutCond

	//Condition for waiting puts
	notFull *concurrent.TimeoutCond
}

// NewDeque return a LinkedBlockingDeque with init capacity
func NewDeque(capacity int) *LinkedBlockingDeque { _ = "STUB: not implemented"; return nil }

// Links provided element as first element, or returns false if full.
// return true if successful, otherwise false
func (q *LinkedBlockingDeque) linkFirst(e interface{}) bool {
	_ = "STUB: not implemented"
	return false
}

// Links provided element as last element, or returns false if full.
// return true} if successful, otherwise false
func (q *LinkedBlockingDeque) linkLast(e interface{}) bool {
	_ = "STUB: not implemented"
	// assert lock.isHeldByCurrentThread();
	return false
}

// Removes and returns the first element, or nil if empty.
func (q *LinkedBlockingDeque) unlinkFirst() interface{} {
	_ = "STUB: not implemented"
	// assert lock.isHeldByCurrentThread();
	return nil
}

//help GC

// Removes and returns the last element, or nil if empty.
func (q *LinkedBlockingDeque) unlinkLast() interface{} { _ = "STUB: not implemented"; return nil }

// help GC

// Unlink the provided node.
func (q *LinkedBlockingDeque) unlink(x *Node) {
	_ = "STUB: not implemented"
	// assert lock.isHeldByCurrentThread();
	return
}

// Don't mess with x's links.  They may still be in use by
// an iterator.

// AddFirst inserts the specified element at the front of this deque if it is
// possible to do so immediately without violating capacity restrictions,
// return error if no space is currently available.
func (q *LinkedBlockingDeque) AddFirst(e interface{}) error { _ = "STUB: not implemented"; return nil }

// AddLast inserts the specified element at the end of this deque if it is
// possible to do so immediately without violating capacity restrictions,
// return error if no space is currently available.
func (q *LinkedBlockingDeque) AddLast(e interface{}) error { _ = "STUB: not implemented"; return nil }

// OfferFirst inserts the specified element at the front of this deque unless it would violate capacity restrictions.
// return if the element was added to this deque
func (q *LinkedBlockingDeque) OfferFirst(e interface{}) bool {
	_ = "STUB: not implemented"
	return false
}

// OfferLast inserts the specified element at the end of this deque unless it would violate capacity restrictions.
// return if the element was added to this deque
func (q *LinkedBlockingDeque) OfferLast(e interface{}) bool {
	_ = "STUB: not implemented"
	return false
}

// PutFirst link the provided element as the first in the queue, waiting until there
// is space to do so if the queue is full.
func (q *LinkedBlockingDeque) PutFirst(ctx context.Context, e interface{}) {
	_ = "STUB: not implemented"
	return
}

// PutLast Link the provided element as the last in the queue, waiting until there
// is space to do so if the queue is full.
func (q *LinkedBlockingDeque) PutLast(ctx context.Context, e interface{}) {
	_ = "STUB: not implemented"
	return
}

// PollFirst retrieves and removes the first element of this deque,
// or returns nil if this deque is empty.
func (q *LinkedBlockingDeque) PollFirst() (e interface{}) { _ = "STUB: not implemented"; return nil }

// PollFirstWithContext retrieves and removes the first element of this deque, waiting
// until the context is done if necessary for an element to become available.
// return NewInterruptedErr when waiting bean interrupted
func (q *LinkedBlockingDeque) PollFirstWithContext(ctx context.Context) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// PollLast retrieves and removes the last element of this deque,
// or returns nil if this deque is empty.
func (q *LinkedBlockingDeque) PollLast() interface{} { _ = "STUB: not implemented"; return nil }

// PollLastWithContext retrieves and removes the last element of this deque, waiting
// until the context is done if necessary for an element to become available.
// return NewInterruptedErr when waiting bean interrupted
func (q *LinkedBlockingDeque) PollLastWithContext(ctx context.Context) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// TakeFirst unlink the first element in the queue, waiting until there is an element
// to unlink if the queue is empty.
// return NewInterruptedErr if wait condition is interrupted
func (q *LinkedBlockingDeque) TakeFirst(ctx context.Context) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// TakeLast unlink the last element in the queue, waiting until there is an element
// to unlink if the queue is empty.
// return NewInterruptedErr if wait condition is interrupted
func (q *LinkedBlockingDeque) TakeLast(ctx context.Context) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// PeekFirst retrieves, but does not remove, the first element of this deque,
// or returns nil if this deque is empty.
func (q *LinkedBlockingDeque) PeekFirst() interface{} { _ = "STUB: not implemented"; return nil }

// PeekLast retrieves, but does not remove, the last element of this deque,
// or returns nil if this deque is empty.
func (q *LinkedBlockingDeque) PeekLast() interface{} { _ = "STUB: not implemented"; return nil }

// RemoveFirstOccurrence removes the first occurrence of the specified element from this deque.
// If the deque does not contain the element, it is unchanged.
// More formally, removes the first element item such that
//
//	o == item
//
// (if such an element exists).
// Returns true if this deque contained the specified element
// (or equivalently, if this deque changed as a result of the call).
func (q *LinkedBlockingDeque) RemoveFirstOccurrence(item interface{}) bool {
	_ = "STUB: not implemented"
	return false
}

// RemoveLastOccurrence removes the last occurrence of the specified element from this deque.
// If the deque does not contain the element, it is unchanged.
// More formally, removes the last element item such that
//
//	o == item
//
// (if such an element exists).
// Returns true if this deque contained the specified element
// (or equivalently, if this deque changed as a result of the call).
func (q *LinkedBlockingDeque) RemoveLastOccurrence(item interface{}) bool {
	_ = "STUB: not implemented"
	return false
}

// InterruptTakeWaiters interrupts the goroutine currently waiting to take an object from the pool.
func (q *LinkedBlockingDeque) InterruptTakeWaiters() { _ = "STUB: not implemented"; return }

// HasTakeWaiters returns true if there are goroutine waiting to take instances from this deque.
// See disclaimer on accuracy in  TimeoutCond.HasWaiters()
func (q *LinkedBlockingDeque) HasTakeWaiters() bool { _ = "STUB: not implemented"; return false }

// ToSlice returns an slice containing all of the elements in this deque, in
// proper sequence (from first to last element).
func (q *LinkedBlockingDeque) ToSlice() []interface{} { _ = "STUB: not implemented"; return nil }

// Size return this LinkedBlockingDeque current elements len, is concurrent safe
func (q *LinkedBlockingDeque) Size() int { _ = "STUB: not implemented"; return 0 }

func (q *LinkedBlockingDeque) size() int {
	_ = "STUB: not implemented"

	// Iterator return a asc iterator of this deque
	return 0
}

func (q *LinkedBlockingDeque) Iterator() Iterator { _ = "STUB: not implemented"; return *new(Iterator) }

// DescendingIterator return a desc iterator of this deque
func (q *LinkedBlockingDeque) DescendingIterator() Iterator {
	_ = "STUB: not implemented"
	return *new(Iterator)
}

func newIterator(q *LinkedBlockingDeque, desc bool) *LinkedBlockingDequeIterator {
	_ = "STUB: not implemented"
	return nil
}

// LinkedBlockingDequeIterator is iterator implements for LinkedBlockingDeque
type LinkedBlockingDequeIterator struct {
	q        *LinkedBlockingDeque
	next     *Node
	nextItem interface{}
	lastRet  *Node
	desc     bool
}

func (iterator *LinkedBlockingDequeIterator) firstNode() *Node {
	_ = "STUB: not implemented"
	return nil
}

func (iterator *LinkedBlockingDequeIterator) nextNode(node *Node) *Node {
	_ = "STUB: not implemented"
	return nil
}

// HasNext return is exist next element
func (iterator *LinkedBlockingDequeIterator) HasNext() bool {
	_ = "STUB: not implemented"
	return false

	// Next return next element, if not exist will return nil
}

func (iterator *LinkedBlockingDequeIterator) Next() interface{} {
	_ = "STUB: not implemented"
	return nil

	//TODO error or nil ?
	//panic(errors.New("NoSuchElement"))
}

func (iterator *LinkedBlockingDequeIterator) advance() { _ = "STUB: not implemented"; return }

func (iterator *LinkedBlockingDequeIterator) succ(n *Node) *Node {
	_ = "STUB: not implemented"
	return nil
}

// Remove current element from dequeue
func (iterator *LinkedBlockingDequeIterator) Remove() { _ = "STUB: not implemented"; return }
