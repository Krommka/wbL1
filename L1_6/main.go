package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	example1()
	example2()
	example3()
	example4()
}

func example1() {
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer fmt.Println("routine 1 return by condition")
		counter := 0
		for {
			time.Sleep(50 * time.Millisecond)
			if counter >= 40 {
				return
			}
			if counter%10 == 0 {
				fmt.Println("Routine 1 working...")
			}
			counter++
		}
	}()
	wg.Wait()
}

func example2() {
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer fmt.Println("Routine 2 stopped by runtime.Goexit()")
		counter := 0
		for {
			time.Sleep(50 * time.Millisecond)
			if counter >= 40 {
				runtime.Goexit()
			}
			if counter%10 == 0 {
				fmt.Println("Routine 2 working...")
			}
			counter++
		}
	}()
	wg.Wait()
}

func example3() {
	stop := make(chan struct{})

	go func(stop <-chan struct{}) {
		defer fmt.Println("Routine 3 stopped by stop channel")
		counter := 0
		for {
			select {
			case <-stop:
				return
			default:
				time.Sleep(50 * time.Millisecond)
				if counter%10 == 0 {
					fmt.Println("Routine 3 working...")
				}
				counter++
			}
		}
	}(stop)

	time.Sleep(time.Second * 2)
	stop <- struct{}{}
}

func example4() {
	wg := sync.WaitGroup{}
	wg.Add(1)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	go func(ctx context.Context) {
		defer wg.Done()
		defer fmt.Println("Routine 4 stopped by context")
		counter := 0
		for {
			select {
			case <-ctx.Done():
				return
			default:
				time.Sleep(50 * time.Millisecond)
				if counter%10 == 0 {
					fmt.Println("Routine 4 working...")
				}
				counter++
			}
		}
	}(ctx)
	wg.Wait()
}
