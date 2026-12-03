// Package ringbench compares three ways for one goroutine to hand events
// to one other goroutine: a mutex-guarded buffer, a buffered channel, and
// a lock-free single-producer single-consumer (SPSC) ring buffer.
package ringbench

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// paddedUint64 keeps each index on its own cache line so the producer and
// consumer do not false-share.
type paddedUint64 struct {
	v atomic.Uint64
	_ [56]byte
}

// SPSCRing is a lock-free ring buffer for exactly one producer and one
// consumer. Slots are contiguous and reused in place: nothing is allocated
// on the hot path. Capacity must be a power of two.
type SPSCRing struct {
	slots []uint64
	mask  uint64
	head  paddedUint64 // next slot the producer writes
	tail  paddedUint64 // next slot the consumer reads
}

func NewSPSCRing(capacity uint64) *SPSCRing {
	if capacity == 0 || capacity&(capacity-1) != 0 {
		panic("capacity must be a power of two")
	}
	return &SPSCRing{slots: make([]uint64, capacity), mask: capacity - 1}
}

// Push blocks (spins with Gosched backoff) until a slot is free.
func (r *SPSCRing) Push(v uint64) {
	for {
		h := r.head.v.Load()
		if h-r.tail.v.Load() < uint64(len(r.slots)) {
			r.slots[h&r.mask] = v
			r.head.v.Store(h + 1)
			return
		}
		runtime.Gosched()
	}
}

// Pop blocks (spins with Gosched backoff) until a value is available.
func (r *SPSCRing) Pop() uint64 {
	for {
		t := r.tail.v.Load()
		if t != r.head.v.Load() {
			v := r.slots[t&r.mask]
			r.tail.v.Store(t + 1)
			return v
		}
		runtime.Gosched()
	}
}

// MutexBuffer is the same ring layout guarded by a single mutex: every
// operation takes the lock.
type MutexBuffer struct {
	mu    sync.Mutex
	slots []uint64
	mask  uint64
	head  uint64
	tail  uint64
}

func NewMutexBuffer(capacity uint64) *MutexBuffer {
	if capacity == 0 || capacity&(capacity-1) != 0 {
		panic("capacity must be a power of two")
	}
	return &MutexBuffer{slots: make([]uint64, capacity), mask: capacity - 1}
}

func (b *MutexBuffer) Push(v uint64) {
	for {
		b.mu.Lock()
		if b.head-b.tail < uint64(len(b.slots)) {
			b.slots[b.head&b.mask] = v
			b.head++
			b.mu.Unlock()
			return
		}
		b.mu.Unlock()
		runtime.Gosched()
	}
}

func (b *MutexBuffer) Pop() uint64 {
	for {
		b.mu.Lock()
		if b.tail != b.head {
			v := b.slots[b.tail&b.mask]
			b.tail++
			b.mu.Unlock()
			return v
		}
		b.mu.Unlock()
		runtime.Gosched()
	}
}
