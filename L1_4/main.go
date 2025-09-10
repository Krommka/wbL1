package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const (
	workerLimit    = 1000000
	workersFlag    = "workers"
	minimumWorkers = 1
	dataSize       = 100
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	numberOfWorkers := getNumberOfWorkers()

	wg := &sync.WaitGroup{}
	inputCh := make(chan interface{})

	for i := 1; i <= int(numberOfWorkers); i++ {
		wg.Add(1)
		go work(ctx, wg, inputCh, i)
	}

	go func() {
		defer close(inputCh)
		for i := 0; i < dataSize; i++ {
			select {
			case <-ctx.Done():
				log.Println("Context done. Sender stopped")
				return
			case inputCh <- i:
				time.Sleep(10 * time.Millisecond)
			}
		}
	}()

	workCompleted := make(chan struct{})
	go func() {
		wg.Wait()
		close(workCompleted)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-workCompleted:
		log.Printf("All work completed successfully")
		cancel()
	case <-quit:
		log.Printf("Shutting down by signal")
		cancel()
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	select {
	case <-workCompleted:
		log.Print("All workers correctly stopped")
	case <-shutdownCtx.Done():
		log.Print("Shutdown timeout exceeded, forced stop")
	}
}

func getNumberOfWorkers() uint {
	numberWorkersPtr := flag.Uint(workersFlag, minimumWorkers, "Number of workers to use")
	flag.Parse()
	if *numberWorkersPtr == 0 || *numberWorkersPtr > workerLimit {
		flag.PrintDefaults()
	}
	return *numberWorkersPtr
}

func work(ctx context.Context, wg *sync.WaitGroup, jobs <-chan interface{}, workerNumber int) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			log.Printf("Context done. Worker %d stopped\n", workerNumber)
			return
		case job, ok := <-jobs:
			if !ok {
				log.Printf("Channel closed. Worker %d stopped\n", workerNumber)
				return
			}
			fmt.Printf("Worker: %d, job: %v\n", workerNumber, job)
		}
	}
}
