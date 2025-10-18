package flock_benchmark

import (
	"math/rand"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/alitto/pond/v2"
	"github.com/panjf2000/ants/v2"
	"github.com/tahsin716/flock"
)

// ============================================================================
// Throughput Under Different Task Durations
// ============================================================================

func BenchmarkThroughput_Flock_Instant(b *testing.B) {
	pool, _ := flock.NewPool(
		flock.WithNumWorkers(runtime.NumCPU()),
		flock.WithQueueSizePerWorker(512),
	)
	defer pool.Shutdown(true)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pool.Submit(func() {
			// Instant task
		})
	}
	pool.Wait()

	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "tasks/sec")
}

func BenchmarkThroughput_Ants_Instant(b *testing.B) {
	pool, _ := ants.NewPool(runtime.NumCPU(), ants.WithPreAlloc(true))
	defer pool.Release()

	var wg sync.WaitGroup

	b.ResetTimer()
	start := time.Now()

	for i := 0; i < b.N; i++ {
		wg.Add(1)
		pool.Submit(func() {
			defer wg.Done()
			// Instant task
		})
	}
	wg.Wait()

	b.ReportMetric(float64(b.N)/time.Since(start).Seconds(), "tasks/sec")
}

func BenchmarkThroughput_Pond_Instant(b *testing.B) {
	pool := pond.NewPool(runtime.NumCPU())
	defer pool.StopAndWait()

	b.ResetTimer()
	start := time.Now()

	for i := 0; i < b.N; i++ {
		pool.Submit(func() {
			// Instant task
		})
	}
	pool.StopAndWait()

	b.ReportMetric(float64(b.N)/time.Since(start).Seconds(), "tasks/sec")
}

func BenchmarkThroughput_Goroutines_Instant(b *testing.B) {
	b.ResetTimer()
	var wg sync.WaitGroup

	start := time.Now()
	for i := 0; i < b.N; i++ {
		wg.Add(1)
		go func() {
			// Instant task
			wg.Done()
		}()
	}
	wg.Wait()

	b.ReportMetric(float64(b.N)/time.Since(start).Seconds(), "tasks/sec")
}

func BenchmarkThroughput_Flock_1us(b *testing.B) {
	pool, _ := flock.NewPool(
		flock.WithNumWorkers(runtime.NumCPU()*2),
		flock.WithQueueSizePerWorker(512),
	)
	defer pool.Shutdown(true)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pool.Submit(func() {
			time.Sleep(time.Microsecond)
		})
	}
	pool.Wait()

	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "tasks/sec")
}

func BenchmarkThroughput_Ants_1us(b *testing.B) {
	pool, _ := ants.NewPool(runtime.NumCPU()*2, ants.WithPreAlloc(true))
	defer pool.Release()

	var wg sync.WaitGroup

	b.ResetTimer()
	start := time.Now()

	for i := 0; i < b.N; i++ {
		wg.Add(1)
		pool.Submit(func() {
			defer wg.Done()
			time.Sleep(time.Microsecond)
		})
	}
	wg.Wait()

	b.ReportMetric(float64(b.N)/time.Since(start).Seconds(), "tasks/sec")
}

func BenchmarkThroughput_Pond_1us(b *testing.B) {
	pool := pond.NewPool(runtime.NumCPU() * 2)
	defer pool.StopAndWait()

	b.ResetTimer()
	start := time.Now()

	for i := 0; i < b.N; i++ {
		pool.Submit(func() {
			time.Sleep(time.Microsecond)
		})
	}
	pool.StopAndWait()

	b.ReportMetric(float64(b.N)/time.Since(start).Seconds(), "tasks/sec")
}

func BenchmarkThroughput_Goroutines_1us(b *testing.B) {
	b.ResetTimer()
	var wg sync.WaitGroup

	start := time.Now()
	for i := 0; i < b.N; i++ {
		wg.Add(1)
		go func() {
			time.Sleep(time.Microsecond)
			wg.Done()
		}()
	}
	wg.Wait()

	b.ReportMetric(float64(b.N)/time.Since(start).Seconds(), "tasks/sec")
}

func BenchmarkThroughput_Flock_10us(b *testing.B) {
	pool, _ := flock.NewPool(
		flock.WithNumWorkers(runtime.NumCPU()*10),
		flock.WithQueueSizePerWorker(512),
	)
	defer pool.Shutdown(true)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pool.Submit(func() {
			time.Sleep(10 * time.Microsecond)
		})
	}
	pool.Wait()

	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "tasks/sec")
}

func BenchmarkThroughput_Ants_10us(b *testing.B) {
	pool, _ := ants.NewPool(runtime.NumCPU()*10, ants.WithPreAlloc(true))
	defer pool.Release()

	var wg sync.WaitGroup

	b.ResetTimer()
	start := time.Now()

	for i := 0; i < b.N; i++ {
		wg.Add(1)
		pool.Submit(func() {
			defer wg.Done()
			time.Sleep(10 * time.Microsecond)
		})
	}
	wg.Wait()

	b.ReportMetric(float64(b.N)/time.Since(start).Seconds(), "tasks/sec")
}

func BenchmarkThroughput_Pond_10us(b *testing.B) {
	pool := pond.NewPool(runtime.NumCPU() * 10)
	defer pool.StopAndWait()

	b.ResetTimer()
	start := time.Now()

	for i := 0; i < b.N; i++ {
		pool.Submit(func() {
			time.Sleep(10 * time.Microsecond)
		})
	}
	pool.StopAndWait()

	b.ReportMetric(float64(b.N)/time.Since(start).Seconds(), "tasks/sec")
}

func BenchmarkThroughput_Goroutines_10us(b *testing.B) {
	b.ResetTimer()
	var wg sync.WaitGroup

	start := time.Now()
	for i := 0; i < b.N; i++ {
		wg.Add(1)
		go func() {
			time.Sleep(10 * time.Microsecond)
			wg.Done()
		}()
	}
	wg.Wait()

	b.ReportMetric(float64(b.N)/time.Since(start).Seconds(), "tasks/sec")
}

// ============================================================================
// Pool vs Goroutine CPU Bound tasks
// ============================================================================

func BenchmarkComparison_Flock_CPUBound(b *testing.B) {
	pool, _ := flock.NewPool()
	defer pool.Shutdown(true)

	cpuWork := func() {
		sum := 0
		for i := 0; i < 1000; i++ {
			sum += i
		}
		_ = sum
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pool.Submit(cpuWork)
	}
	pool.Wait()
}

func BenchmarkComparison_Ants_CPUBound(b *testing.B) {
	pool, _ := ants.NewPool(runtime.NumCPU(), ants.WithPreAlloc(true))
	defer pool.Release()

	cpuWork := func() {
		sum := 0
		for i := 0; i < 1000; i++ {
			sum += i
		}
		_ = sum
	}

	var wg sync.WaitGroup

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		wg.Add(1)
		pool.Submit(func() {
			defer wg.Done()
			cpuWork()
		})
	}
	wg.Wait()
}

func BenchmarkComparison_Pond_CPUBound(b *testing.B) {
	pool := pond.NewPool(runtime.NumCPU())
	defer pool.StopAndWait()

	cpuWork := func() {
		sum := 0
		for i := 0; i < 1000; i++ {
			sum += i
		}
		_ = sum
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pool.Submit(cpuWork)
	}
	pool.StopAndWait()
}

func BenchmarkComparison_Goroutines_CPUBound(b *testing.B) {
	cpuWork := func() {
		sum := 0
		for i := 0; i < 1000; i++ {
			sum += i
		}
		_ = sum
	}

	b.ResetTimer()
	var wg sync.WaitGroup
	for i := 0; i < b.N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cpuWork()
		}()
	}
	wg.Wait()
}

// ============================================================================
// Pool vs Goroutine Memory Allocation
// ============================================================================

func BenchmarkComparison_Flock_MemoryAlloc(b *testing.B) {
	pool, _ := flock.NewPool()
	defer pool.Shutdown(true)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		pool.Submit(func() {})
	}
	pool.Wait()
}

func BenchmarkComparison_Ants_MemoryAlloc(b *testing.B) {
	pool, _ := ants.NewPool(runtime.NumCPU())
	defer pool.Release()

	var wg sync.WaitGroup

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		wg.Add(1)
		pool.Submit(func() {
			defer wg.Done()
		})
	}
	wg.Wait()
}

func BenchmarkComparison_Pond_MemoryAlloc(b *testing.B) {
	pool := pond.NewPool(runtime.NumCPU())
	defer pool.StopAndWait()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		pool.Submit(func() {})
	}
	pool.StopAndWait()
}

func BenchmarkComparison_Goroutines_MemoryAlloc(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()

	var wg sync.WaitGroup
	for i := 0; i < b.N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
		}()
	}
	wg.Wait()
}

// ============================================================================
// Pool vs Goroutine under different loads
// ============================================================================

func Benchmark_Flock_MixedLoad(b *testing.B) {
	slowTask := func() { time.Sleep(100 * time.Microsecond) }
	fastTask := func() {}

	pool, _ := flock.NewPool(
		flock.WithNumWorkers(runtime.NumCPU()*10),
		flock.WithQueueSizePerWorker(512),
	)
	defer pool.Shutdown(true)

	b.ResetTimer()
	b.SetParallelism(100)

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			// Random workload pattern: 10% slow, 90% fast
			if rand.Intn(10) == 0 {
				pool.Submit(slowTask)
			} else {
				pool.Submit(fastTask)
			}

			// Small jitter between requests (simulating uneven arrivals)
			if rand.Intn(100) == 0 {
				time.Sleep(50 * time.Microsecond)
			}
		}
	})

	pool.Wait()
}

func Benchmark_Ants_MixedLoad(b *testing.B) {
	slowTask := func() { time.Sleep(100 * time.Microsecond) }
	fastTask := func() {}

	pool, _ := ants.NewPool(runtime.NumCPU() * 10)
	defer pool.Release()

	var wg sync.WaitGroup

	b.ResetTimer()
	b.SetParallelism(100)

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			wg.Add(1)
			if rand.Intn(10) == 0 {
				pool.Submit(func() {
					defer wg.Done()
					slowTask()
				})
			} else {
				pool.Submit(func() {
					defer wg.Done()
					fastTask()
				})
			}

			if rand.Intn(100) == 0 {
				time.Sleep(50 * time.Microsecond)
			}
		}
	})

	wg.Wait()
}

func Benchmark_Pond_MixedLoad(b *testing.B) {
	slowTask := func() { time.Sleep(100 * time.Microsecond) }
	fastTask := func() {}

	pool := pond.NewPool(runtime.NumCPU() * 10)
	defer pool.StopAndWait()

	b.ResetTimer()
	b.SetParallelism(100)

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if rand.Intn(10) == 0 {
				pool.Submit(slowTask)
			} else {
				pool.Submit(fastTask)
			}

			if rand.Intn(100) == 0 {
				time.Sleep(50 * time.Microsecond)
			}
		}
	})

	pool.StopAndWait()
}

func Benchmark_Goroutines_MixedLoad(b *testing.B) {
	slowTask := func() { time.Sleep(100 * time.Microsecond) }
	fastTask := func() {}

	var wg sync.WaitGroup
	b.ResetTimer()
	b.SetParallelism(100)

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			wg.Add(1)
			if rand.Intn(10) == 0 {
				go func() {
					defer wg.Done()
					slowTask()
				}()
			} else {
				go func() {
					defer wg.Done()
					fastTask()
				}()
			}

			// Random request jitter
			if rand.Intn(100) == 0 {
				time.Sleep(50 * time.Microsecond)
			}
		}
	})

	wg.Wait()
}

func BenchmarkBurst_Flock_SpikeyLoad(b *testing.B) {
	pool, _ := flock.NewPool(
		flock.WithNumWorkers(runtime.NumCPU()*10),
		flock.WithQueueSizePerWorker(512),
	)
	defer pool.Shutdown(true)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate burst: 100 tasks at once
		for j := 0; j < 100; j++ {
			pool.Submit(func() {
				time.Sleep(10 * time.Microsecond)
			})
		}
		pool.Wait()

		// Small gap between bursts
		time.Sleep(100 * time.Microsecond)
	}
}

func BenchmarkBurst_Ants_SpikeyLoad(b *testing.B) {
	pool, _ := ants.NewPool(runtime.NumCPU()*10, ants.WithPreAlloc(true))
	defer pool.Release()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		wg.Add(100)

		for j := 0; j < 100; j++ {
			pool.Submit(func() {
				defer wg.Done()
				time.Sleep(10 * time.Microsecond)
			})
		}
		wg.Wait()

		time.Sleep(100 * time.Microsecond)
	}
}

func BenchmarkBurst_Pond_SpikeyLoad(b *testing.B) {
	pool := pond.NewPool(runtime.NumCPU() * 10)
	defer pool.StopAndWait()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		for j := 0; j < 100; j++ {
			pool.Submit(func() {
				time.Sleep(10 * time.Microsecond)
			})
		}

		time.Sleep(100 * time.Microsecond)
	}
}

func BenchmarkBurst_Goroutines_SpikeyLoad(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		wg.Add(100)

		// Simulate burst: 100 goroutines at once
		for j := 0; j < 100; j++ {
			go func() {
				defer wg.Done()
				time.Sleep(10 * time.Microsecond)
			}()
		}
		wg.Wait()

		// Small gap between bursts
		time.Sleep(100 * time.Microsecond)
	}
}

// ============================================================================
// Memory Pressure Benchmarks
// ============================================================================

func BenchmarkMemory_Pool_GCPressure(b *testing.B) {
	pool, _ := flock.NewPool(
		flock.WithQueueSizePerWorker(512),
	)
	defer pool.Shutdown(true)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		pool.Submit(func() {
			// Create garbage
			for j := 0; j < 100; j++ {
				_ = make([]byte, 64)
			}
		})
	}
	pool.Wait()
}

func BenchmarkMemory_Ants_GCPressure(b *testing.B) {
	pool, _ := ants.NewPool(runtime.NumCPU())
	defer pool.Release()

	var wg sync.WaitGroup

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		wg.Add(1)
		pool.Submit(func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = make([]byte, 64)
			}
		})
	}
	wg.Wait()
}

func BenchmarkMemory_Pond_GCPressure(b *testing.B) {
	pool := pond.NewPool(runtime.NumCPU())
	defer pool.StopAndWait()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		pool.Submit(func() {
			for j := 0; j < 100; j++ {
				_ = make([]byte, 64)
			}
		})
	}
	pool.StopAndWait()
}

func BenchmarkMemory_Goroutines_GCPressure(b *testing.B) {
	var wg sync.WaitGroup

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Create garbage
			for j := 0; j < 100; j++ {
				_ = make([]byte, 64)
			}
		}()
	}
	wg.Wait()
}

// ============================================================================
// Contention Benchmarks
// ============================================================================

func BenchmarkContention_Flock_HighSubmitters(b *testing.B) {
	pool, _ := flock.NewPool(flock.WithNumWorkers(runtime.NumCPU() * 10))
	defer pool.Shutdown(true)

	b.ResetTimer()
	b.SetParallelism(100) // Many submitters
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			pool.Submit(func() {
				time.Sleep(time.Microsecond)
			})
		}
	})
	pool.Wait()
}

func BenchmarkContention_Ants_HighSubmitters(b *testing.B) {
	pool, _ := ants.NewPool(runtime.NumCPU()*10, ants.WithPreAlloc(true))
	defer pool.Release()

	var wg sync.WaitGroup

	b.ResetTimer()
	b.SetParallelism(100)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			wg.Add(1)
			pool.Submit(func() {
				defer wg.Done()
				time.Sleep(time.Microsecond)
			})
		}
	})
	wg.Wait()
}

func BenchmarkContention_Pond_HighSubmitters(b *testing.B) {
	pool := pond.NewPool(runtime.NumCPU() * 10)
	defer pool.StopAndWait()

	b.ResetTimer()
	b.SetParallelism(100)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			pool.Submit(func() {
				time.Sleep(time.Microsecond)
			})
		}
	})
	pool.StopAndWait()
}

func BenchmarkContention_Goroutines_HighSubmitters(b *testing.B) {
	var wg sync.WaitGroup

	b.ResetTimer()
	b.SetParallelism(100) // Many submitters
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			wg.Add(1)
			go func() {
				defer wg.Done()
				time.Sleep(time.Microsecond)
			}()
		}
	})
	wg.Wait()
}
