package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

/* ===== Інтерфейс лічильника ===== */
type Counter interface {
	Inc()
	Value() int64
}

/* ===== Лічильник з sync.Mutex ===== */
type MutexCounter struct {
	value int64
	mu    sync.Mutex
}

func (c *MutexCounter) Inc() {
	c.mu.Lock()
	c.value++
	c.mu.Unlock()
}

func (c *MutexCounter) Value() int64 {
	return c.value
}

/* ===== Лічильник з sync/atomic ===== */
type AtomicCounter struct {
	value int64
}

func (c *AtomicCounter) Inc() {
	atomic.AddInt64(&c.value, 1)
}

func (c *AtomicCounter) Value() int64 {
	return atomic.LoadInt64(&c.value)
}

/* ===== Benchmark ===== */
func runBenchmark(c Counter, numGoroutines int, opsPerGoroutine int) time.Duration {
	start := time.Now()
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				c.Inc()
			}
		}()
	}

	wg.Wait()
	return time.Since(start)
}

/* ===== main ===== */
func main() {
	numGoroutines := 1000
	opsPerGoroutine := 10000
	expected := int64(numGoroutines * opsPerGoroutine)

	fmt.Println("Початок бенчмарку...")
	fmt.Println("Горутин:", numGoroutines,
		"Операцій на горутину:", opsPerGoroutine)
	fmt.Println("Очікуване загальне значення:", expected)

	/* ===== sync.Mutex ===== */
	mutexCounter := &MutexCounter{}
	fmt.Println("\nТестування sync.Mutex...")
	timeMutex := runBenchmark(mutexCounter, numGoroutines, opsPerGoroutine)
	fmt.Printf("sync.Mutex:\nЧас: %v, Результат: %d\n",
		timeMutex, mutexCounter.Value())

	/* ===== sync/atomic ===== */
	atomicCounter := &AtomicCounter{}
	fmt.Println("\nТестування sync/atomic...")
	timeAtomic := runBenchmark(atomicCounter, numGoroutines, opsPerGoroutine)
	fmt.Printf("sync/atomic:\nЧас: %v, Результат: %d\n",
		timeAtomic, atomicCounter.Value())

	fmt.Printf(
		"\nАтомарні операції швидші у %.2f разів\n",
		float64(timeMutex)/float64(timeAtomic),
	)
}
