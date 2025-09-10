package main

import (
	"flag"
	"fmt"
	"sync"
)

const (
	workerLimit    = 1000000
	workersFlag    = "workers"
	minimumWorkers = 1
	dataSize       = 100
)

func main() {
	numberOfWorkers := getNumberOfWorkers()

	wg := &sync.WaitGroup{}
	inputCh := make(chan interface{})

	for i := 1; i <= int(numberOfWorkers); i++ {
		wg.Add(1)
		go work(wg, inputCh, i)
	}

	for i := 0; i < dataSize; i++ {
		inputCh <- i
	}
	close(inputCh)
	wg.Wait()

}

func getNumberOfWorkers() uint {
	numberWorkersPtr := flag.Uint(workersFlag, minimumWorkers, "Number of workers to use")
	flag.Parse()
	if *numberWorkersPtr == 0 || *numberWorkersPtr > workerLimit {
		flag.PrintDefaults()
	}
	return *numberWorkersPtr
}

func work(wg *sync.WaitGroup, jobs <-chan interface{}, workerNumber int) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("Worker:%d, job: %d\n", workerNumber, job)
	}
}
