package ringbench

import "testing"

// Each benchmark hands b.N values from one producer goroutine to one
// consumer goroutine. The producer runs on the benchmark goroutine, so the
// reported ns/op is the producer-side cost of the handoff, including
// backpressure when the buffer is full.

func BenchmarkMutexBuffer(b *testing.B) {
	buf := NewMutexBuffer(1024)
	done := make(chan struct{})
	go func() {
		for i := 0; i < b.N; i++ {
			buf.Pop()
		}
		close(done)
	}()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Push(uint64(i))
	}
	b.StopTimer()
	<-done
}

func BenchmarkBufferedChannel(b *testing.B) {
	ch := make(chan uint64, 1024)
	done := make(chan struct{})
	go func() {
		for i := 0; i < b.N; i++ {
			<-ch
		}
		close(done)
	}()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ch <- uint64(i)
	}
	b.StopTimer()
	<-done
}

func BenchmarkSPSCRing(b *testing.B) {
	r := NewSPSCRing(1024)
	done := make(chan struct{})
	go func() {
		for i := 0; i < b.N; i++ {
			r.Pop()
		}
		close(done)
	}()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Push(uint64(i))
	}
	b.StopTimer()
	<-done
}
