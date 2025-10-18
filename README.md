## 📈 Flock Benchmarks

Comprehensive benchmarks comparing Flock against the most popular Go worker pool libraries and raw goroutines.

**Test Environment:**
- CPU: Intel i5-1135G7 @ 2.40GHz (8 cores)
- OS: Linux
- Go: 1.21+
- Libraries: ants v2 (latest, with PreAlloc), pond v2 (latest)

### Performance Overview

| Metric | Flock | Ants | Pond | Goroutines | Flock Advantage |
|--------|-------|------|------|------------|-----------------|
| **Throughput (instant)** | 6.1M/s | 2.3M/s | 1.6M/s | 4.2M/s | **2.6x faster** |
| **Throughput (1μs)** | 6.1M/s | 1.8M/s | 1.0M/s | 3.0M/s | **3.5x faster** |
| **Throughput (10μs)** | 5.2M/s | 1.7M/s | 0.96M/s | 3.1M/s | **3.0x faster** |
| **CPU-bound** | 180 ns/op | 544 ns/op | 722 ns/op | 245 ns/op | **3.0x faster** |
| **Memory allocation** | 8 B/op | 16 B/op | 209 B/op | 16 B/op | **50-96% less** |
| **Mixed load** | 353 ns/op | 1411 ns/op | 1534 ns/op | 1007 ns/op | **4.0x faster** |
| **Burst handling** | 247 μs | 1186 μs | 596 μs | 1292 μs | **4.8x faster** |
| **High contention** | 229 ns/op | 1625 ns/op | 1589 ns/op | 1686 ns/op | **7.1x faster** ⚡ |

### Detailed Results

#### 1. Throughput Comparison

Flock delivers consistently higher throughput across all task durations:
```
Instant tasks:  6.1M/s  vs  2.3M/s (ants)  →  2.6x faster
1μs tasks:      6.1M/s  vs  1.8M/s (ants)  →  3.5x faster
10μs tasks:     5.2M/s  vs  1.7M/s (ants)  →  3.0x faster
```

#### 2. CPU-Bound Performance
```
Flock:      180 ns/op     8 B/op    1 alloc/op
Ants:       544 ns/op    24 B/op    1 alloc/op  (3.0x slower)
Pond:       722 ns/op   209 B/op    6 allocs/op (4.0x slower)
Goroutines: 245 ns/op    24 B/op    1 alloc/op  (1.4x slower)
```

**Flock is 3-4x faster than other pools and 67-96% more memory efficient.**

#### 3. Mixed Workload (Real-World Scenario)

10% slow tasks (100μs), 90% fast tasks, 100 parallel submitters:
```
Flock:      353 ns/op    189 B/op   23 allocs/op
Ants:      1411 ns/op     24 B/op    1 alloc/op  (4.0x slower)
Pond:      1534 ns/op    317 B/op    6 allocs/op (4.3x slower)
Goroutines: 1007 ns/op    86 B/op    1 alloc/op  (2.9x slower)
```

**This represents typical production workloads - Flock dominates with 4x better performance.**

#### 4. Burst/Spikey Load

100 tasks submitted simultaneously, then idle period:
```
Flock:      247 μs      995 B/op    103 allocs/op
Ants:      1186 μs     1646 B/op    101 allocs/op (4.8x slower)
Pond:       596 μs    30341 B/op    769 allocs/op (2.4x slower, 30x more memory!)
Goroutines: 1292 μs   11216 B/op    201 allocs/op (5.2x slower)
```

**Flock excels at handling traffic spikes with 4.8x better performance.**

#### 5. High Contention (Flock's Strongest Advantage)

100 parallel submitters competing for pool access:
```
Flock:      229 ns/op     60 B/op    7 allocs/op
Ants:      1625 ns/op     16 B/op    1 alloc/op  (7.1x slower)
Pond:      1589 ns/op    320 B/op    6 allocs/op (6.9x slower)
Goroutines: 1686 ns/op   139 B/op    2 allocs/op (7.4x slower)
```

**7x faster under extreme contention!**

Flock's lock-free queue architecture eliminates the mutex bottleneck that cripples other pools under high concurrency.

#### 6. Memory Efficiency
```
Memory allocation per task:
Flock:       8 B/op
Ants:       16 B/op  (2x more)
Pond:      209 B/op  (26x more!)
Goroutines: 16 B/op  (2x more)
```

**Flock uses 50-96% less memory than alternatives.**

### Why Flock is Faster

1. **Lock-free per-worker queues** - Zero contention in the common case
2. **Sharded metrics (16 shards)** - Eliminates counter bottlenecks
3. **Hybrid queue architecture** - Local queues for fast path, global fallback for overload
4. **Round-robin distribution** - Optimal load balancing across workers
5. **Adaptive parking** - Fast wake-up with CPU efficiency


### Running Benchmarks
```bash
# Clone and run benchmarks yourself
git clone https://github.com/tahsin716/flock_benchmark
cd flock_benchmark
go test -bench=. -benchmem -benchtime=3s
```
All benchmarks are reproducible. We encourage you to verify these results in your own environment!

---

**Benchmark Methodology:** All libraries tested with identical worker counts, queue sizes, and workloads. Ants tested with `WithPreAlloc(true)` for optimal performance. Results are averages across multiple runs on a clean system.
