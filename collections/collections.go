package collections

import (
	"sync"
)

// Iterator interface for collection
// see LinkedBlockDequeIterator
type Iterator interface {
	HasNext() bool
	Next() interface{}
	Remove()
}

// SyncIdentityMap is a concurrent safe map
// use key's pointer as map key
type SyncIdentityMap struct {
	sync.RWMutex
	m map[uintptr]interface{}
}

// NewSyncMap return a new SyncIdentityMap
func NewSyncMap() *SyncIdentityMap { _ = "STUB: not implemented"; return nil }

// Get by key
func (m *SyncIdentityMap) Get(key interface{}) interface{} { _ = "STUB: not implemented"; return nil }

func genKey(key interface{}) uintptr { _ = "STUB: not implemented"; return 0 }

// Put key and value to map
func (m *SyncIdentityMap) Put(key interface{}, value interface{}) {
	_ = "STUB: not implemented"
	return
}

// Remove value by key
func (m *SyncIdentityMap) Remove(key interface{}) { _ = "STUB: not implemented"; return }

// Size return map len, and is concurrent safe
func (m *SyncIdentityMap) Size() int { _ = "STUB: not implemented"; return 0 }

// Values copy all map's value to slice
func (m *SyncIdentityMap) Values() []interface{} { _ = "STUB: not implemented"; return nil }
