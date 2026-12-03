# go-ringbuffer-benchmarks

Go micro-benchmark comparing Mutex, Buffered Channel, and Lock-Free SPSC Ring Buffer for 50k+ EPS ingestion.

One producer hands events to one consumer. Three ways to do it:

| Variant | File | How it works |
| --- | --- | --- |
| Mutex-guarded buffer | `ring.go` (`MutexBuffer`) | Ring layout, every Push/Pop takes one mutex |
| Buffered channel | `bench_test.go` | `chan uint64` with capacity 1024 |
| Lock-free SPSC ring | `ring.go` (`SPSCRing`) | Contiguous slots reused in place, atomic head/tail on separate cache lines, no allocation and no locks on the hot path |

## Results

`go test -run '^$' -bench . -benchtime 2s -count 3` (raw output in `BENCHMARKS.txt`):

| Variant | ns/op | Handoffs/sec |
| --- | --- | --- |
| Mutex-guarded buffer | 30.0 | ~33M |
| Buffered channel | 37.8 | ~26M |
| Lock-free SPSC ring | 23.9 | ~42M |

The SPSC ring is about 20% faster than the mutex buffer and 37% faster than a
buffered channel on this machine, and every variant is far above the 50k+
events/sec target the ingestion path needed.

Environment: Linux amd64, 1 vCPU (Intel Xeon Platinum 8375C @ 2.90GHz),
go1.26.6, no core pinning. Numbers are producer-side per-handoff cost
including backpressure; rerun on your own hardware before quoting them.

## Run it

```
go test ./...
go test -run '^$' -bench . -benchtime 2s -count 3
```

## Why the ring wins

- No mutex: producer and consumer each own one index (`head` for the
  producer, `tail` for the consumer), so there is no shared lock to contend
  on.
- No allocation per event: slots are reused in place.
- Cache-friendly: slots are one contiguous slice, and the two indexes sit on
  separate cache lines to avoid false sharing.

Java version of the same comparison:
[jvm-concurrency-benchmarks](https://github.com/AnshSaxena05/jvm-concurrency-benchmarks)
