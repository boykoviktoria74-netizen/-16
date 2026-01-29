package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

/* ===== Інтерфейс кешу ===== */
type Cache interface {
	Set(key string, value int)
	Get(key string) int
}

/* ===== Cache з sync.Mutex ===== */
type CacheMap struct {
	data map[string]int
	mu   sync.Mutex
}

func (c *CacheMap) Set(key string, value int) {
	c.mu.Lock()
	c.data[key] = value
	c.mu.Unlock()
}

func (c *CacheMap) Get(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.data[key]
}

/* ===== Cache з sync.RWMutex ===== */
type RWCacheMap struct {
	data map[string]int
	mu   sync.RWMutex
}

func (c *RWCacheMap) Set(key string, value int) {
	c.mu.Lock()
	c.data[key] = value
	c.mu.Unlock()
}

func (c *RWCacheMap) Get(key string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data[key]
}

/* ===== Benchmark ===== */
func runBenchmark(c Cache, numGoroutines int, readPercent float64) time.Duration {
	start := time.Now()
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				if rand.Float64() < readPercent {
					c.Get("item50")
				} else {
					c.Set("item50", rand.Intn(100))
				}
			}
		}()
	}

	wg.Wait()
	return time.Since(start)
}

/* ===== main ===== */
func main() 
	rand.Seed(time.Now().UnixNano())

	fmt.Println("Початок бенчмарку (100 горутин, 1000 операцій/горутина)...")

	cache := &CacheMap{data: make(map[string]int)}
	rwCache := &RWCacheMap{data: make(map[string]int)}

	for i := 0; i < 100; i++ {
		key := fmt.Sprintf("item%d", i)
		cache.Set(key, i)
		rwCache.Set(key, i)
	}

	/* ===== СЦЕНАРІЙ 1 ===== */
	fmt.Println("\nСценарій 1:")
	fmt.Println("90% ЧИТАННЯ / 10% ЗАПИСУ")

	t1 := runBenchmark(cache, 100, 0.9)
	t2 := runBenchmark(rwCache, 100, 0.9)

	fmt.Println("sync.Mutex:")
	fmt.Println(t1)
	fmt.Println("sync.RWMutex:")
	fmt.Println(t2)
	fmt.Printf(">> RWMutex швидший у %.2f разів\n", float64(t1)/float64(t2))

	/* ===== СЦЕНАРІЙ 2 ===== */
	fmt.Println("\nСценарій 2:")
	fmt.Println("50% ЧИТАННЯ / 50% ЗАПИСУ")

	t1 = runBenchmark(cache, 100, 0.5)
	t2 = runBenchmark(rwCache, 100, 0.5)

	fmt.Println("sync.Mutex:")
	fmt.Println(t1)
	fmt.Println("sync.RWMutex:")
	fmt.Println(t2)
	fmt.Printf(">> RWMutex швидший у %.2f разів\n", float64(t1)/float64(t2))

	/* ===== СЦЕНАРІЙ 3 ===== */
	fmt.Println("\nСценарій 3:")
	fmt.Println("10% ЧИТАННЯ / 90% ЗАПИСУ")

	t1 = runBenchmark(cache, 100, 0.1)
	t2 = runBenchmark(rwCache, 100, 0.1)

	fmt.Println("sync.Mutex:")
	fmt.Println(t1)
	fmt.Println("sync.RWMutex:")
	fmt.Println(t2)
	fmt.Printf(">> RWMutex швидший у %.2f разів\n", float64(t1)/float64(t2))
	fmt.Println("Додано нову функцію у новій гілці")

}
