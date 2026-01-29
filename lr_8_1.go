package main

import (
	"fmt"
	"sync"
)

var counter int
var mu sync.Mutex

func main() {
	for r := 1; r <= 10; r++ {
		counter = 0
		var wg sync.WaitGroup

		for i := 0; i < 1000; i++ {
			wg.Add(1)
			go func() {
				mu.Lock()
				counter++
				mu.Unlock()
				wg.Done()
			}()
		}

		wg.Wait()
		fmt.Println("Значення counter після 1000 ітераційййй:", counter)
	}
}
