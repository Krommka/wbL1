package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	wg := &sync.WaitGroup{}

	counter := NewCounter()
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				counter.Increment()
			}
		}()
	}

	wg.Wait()
	fmt.Println(counter.Value())

}

type Counter struct {
	counter int64
}

func NewCounter() *Counter {
	return &Counter{}
}

func (c *Counter) Increment() {
	atomic.AddInt64(&c.counter, 1)
}

func (c *Counter) Value() int64 {
	return atomic.LoadInt64(&c.counter)
}
