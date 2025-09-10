package main

import (
	"fmt"
	"sync"
)

const (
	workers   = 4
	sliceSize = 5
)

func main() {
	sl := make([]int, sliceSize)
	for i := 0; i < sliceSize; i++ {
		sl[i] = i * 2
	}

	inputCh := make(chan int)
	resultCh := make(chan int)
	wg := &sync.WaitGroup{}

	for range workers {
		wg.Add(1)
		go worker(wg, inputCh, resultCh)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	go func() {
		for _, v := range sl {
			inputCh <- v
		}
		close(inputCh)
	}()

	for v := range resultCh {
		fmt.Println(v)
	}
}

func worker(wg *sync.WaitGroup, input <-chan int, result chan<- int) {
	defer wg.Done()
	for v := range input {
		result <- v * v
	}
}
