package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const N = 3

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\nReceived interrupt signal, shutting down...")
		cancel()
	}()

	input := make(chan int)
	wg := &sync.WaitGroup{}
	wg.Add(2)
	go sender(ctx, wg, input)
	go receiver(ctx, wg, input)

	wg.Wait()
	log.Println("Program stopped correctly")

}

func receiver(ctx context.Context, wg *sync.WaitGroup, input <-chan int) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			log.Println("Context done. Receiver stopped")
			return
		case i, ok := <-input:
			if !ok {
				log.Println("Channel closed. Receiver stopped")
				return
			}
			fmt.Println("Received ", i)

		}
	}
}

func sender(ctx context.Context, wg *sync.WaitGroup, output chan<- int) {
	defer wg.Done()
	defer close(output)
	data := 0
	if ctx.Err() != nil {
		return
	}
	timeOut := time.NewTimer(N * time.Second)
	defer timeOut.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Println("Context done. Sender stopped")
			return
		case <-timeOut.C:
			log.Println("Timeout. Sender stopped")
			return
		default:
			select {
			case output <- data:
				data++
				time.Sleep(10 * time.Millisecond)
			case <-ctx.Done():
				log.Println("Context done. Sender stopped")
				return
			}
		}
	}
}
