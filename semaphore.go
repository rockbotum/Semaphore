package main

import (
	"fmt"
	"sync"
	"time"
)

// semaphore ограничивает количество одновременно выполняющихся задач.
// Реализация на буферизованном канале: ёмкость канала = максимум.
type semaphore struct {
	ch chan struct{}
}

func NewSemaphore(limit int) semaphore {
	return semaphore{
		ch: make(chan struct{}, limit),
	}
}

// Acquire занимает один слот. Блокируется, если все слоты заняты.
func (s *semaphore) Acquire() {
	s.ch <- struct{}{}
}

// Release освобождает слот.
func (s *semaphore) Release() {
	<-s.ch
}

// Semaphore демонстрирует ограничение параллелизма: 10 задач, но одновременно
// выполняются не больше трёх.
func Semaphore() {
	s := NewSemaphore(3)

	var wg sync.WaitGroup
	for i := 1; i <= 10; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			s.Acquire()
			defer s.Release()

			fmt.Printf("start  task %d (in queue: %d)\n", i, len(s.ch))
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("finish task %d\n", i)
		}(i)
	}

	wg.Wait()
}
