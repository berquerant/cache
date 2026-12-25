package cache

import (
	"fmt"
	"sync"
)

// Infinity is an unlimited cache.
type Infinity[K comparable, V any] struct {
	sync.Mutex
	Stat
	db     map[K]V
	source Source[K, V]
}

// NewInfinity returns a new unlimited cache.
// It panics with ErrNoSource if source is nil.
func NewInfinity[K comparable, V any](source Source[K, V]) *Infinity[K, V] {
	if source == nil {
		panic(ErrNoSource)
	}
	return &Infinity[K, V]{
		db:     make(map[K]V),
		source: source,
	}
}

func (f *Infinity[K, V]) Get(key K) (V, error) {
	f.Lock()
	defer f.Unlock()

	if v, ok := f.db[key]; ok {
		f.incHit()
		return v, nil
	}
	f.incMiss()

	value, err := f.source(key)
	if err != nil {
		var v V
		return v, err
	}

	f.incSize()
	f.db[key] = value
	return value, nil
}

func (f *Infinity[K, V]) String() string {
	f.Lock()
	defer f.Unlock()
	return fmt.Sprintf("db %v", f.db)
}
