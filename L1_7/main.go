package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	mp := NewConcurrentMap()
	wg := &sync.WaitGroup{}
	write := make(chan struct{})
	read := make(chan struct{})

	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-write
			mp.Set(0, i)
			fmt.Printf("Goroutine #%d writes: %d\n", i, i)

			<-read
			val, ok := mp.Get(0)
			if ok {
				fmt.Printf("Goroutine #%d read: %d\n", i, val)
			}
		}()
	}
	fmt.Println("All goroutines writes")
	close(write)

	time.Sleep(10 * time.Millisecond)
	fmt.Println("All goroutines reads")
	close(read)
	wg.Wait()
}

type ConcurrentMap struct {
	cache map[int]int
	mu    sync.RWMutex
}

func NewConcurrentMap() *ConcurrentMap {
	return &ConcurrentMap{
		cache: make(map[int]int),
		mu:    sync.RWMutex{},
	}
}

func (c *ConcurrentMap) Set(k, v int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[k] = v
}

func (c *ConcurrentMap) Get(k int) (v int, ok bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok = c.cache[k]
	return
}
