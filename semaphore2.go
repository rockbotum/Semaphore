package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Semaphore2 — тот же паттерн, но на голом буферизованном канале без обёртки.
// Дополнительно измеряет фактический максимум одновременных исполнителей,
// чтобы увидеть, что лимит действительно работает.
func Semaphore2() {
	const limit = 2

	slots := make(chan struct{}, limit)

	var wg sync.WaitGroup
	var active, maxActive atomic.Int32

	for i := 1; i <= 10; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			slots <- struct{}{}

			current := active.Add(1)
			for {
				observed := maxActive.Load()
				if current <= observed || maxActive.CompareAndSwap(observed, current) {
					break
				}
			}

			fmt.Printf("start  task %d (active: %d)\n", i, current)
			time.Sleep(10 * time.Millisecond)
			fmt.Printf("finish task %d\n", i)

			active.Add(-1)
			<-slots
		}(i)
	}

	wg.Wait()
	fmt.Printf("max concurrent: %d (limit %d)\n", maxActive.Load(), limit)
}
