// Package cache provides an in-memory cache.
package cache

import (
	"errors"
	"sync/atomic"
)

// Cache is an in-memory cache.
type Cache[K comparable, V any] interface {
	Get(key K) (V, error)
}

// Source is a data source of a cache.
type Source[K comparable, V any] func(K) (V, error)

// Stat is a simple cache statistics report.
// All exported methods are safe for concurrent use.
type Stat struct {
	hit  atomic.Int64
	miss atomic.Int64
	size atomic.Int64
}

// Hit returns the number of cache hits.
func (s *Stat) Hit() int { return int(s.hit.Load()) }

// Miss returns the number of cache misses.
func (s *Stat) Miss() int { return int(s.miss.Load()) }

// Size returns the current number of cached entries.
func (s *Stat) Size() int { return int(s.size.Load()) }

func (s *Stat) incHit()       { s.hit.Add(1) }
func (s *Stat) incMiss()      { s.miss.Add(1) }
func (s *Stat) incSize()      { s.size.Add(1) }
func (s *Stat) decSize()      { s.size.Add(-1) }
func (s *Stat) setSize(n int) { s.size.Store(int64(n)) }

var (
	// ErrInvalidSize is returned by a constructor of `Cache` when the max size is not proper.
	ErrInvalidSize = errors.New("InvalidSize")
	// ErrNoSource is returned by a constructor of `Cache` when the source function is nil.
	ErrNoSource = errors.New("NoSource")
)
