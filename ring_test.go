package ringbench

import "testing"

func TestSPSCRing(t *testing.T) {
	r := NewSPSCRing(1024)
	const n = 100000
	done := make(chan uint64, 1)
	go func() {
		var sum uint64
		for i := 0; i < n; i++ {
			sum += r.Pop()
		}
		done <- sum
	}()
	for i := 0; i < n; i++ {
		r.Push(uint64(i))
	}
	got := <-done
	want := uint64(n-1) * uint64(n) / 2
	if got != want {
		t.Fatalf("sum mismatch: got %d want %d", got, want)
	}
}

func TestMutexBuffer(t *testing.T) {
	b := NewMutexBuffer(1024)
	const n = 100000
	done := make(chan uint64, 1)
	go func() {
		var sum uint64
		for i := 0; i < n; i++ {
			sum += b.Pop()
		}
		done <- sum
	}()
	for i := 0; i < n; i++ {
		b.Push(uint64(i))
	}
	got := <-done
	want := uint64(n-1) * uint64(n) / 2
	if got != want {
		t.Fatalf("sum mismatch: got %d want %d", got, want)
	}
}
