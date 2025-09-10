package main

import (
	"fmt"
	"sync"
	"time"
)

func fetch(i int) {
	time.Sleep(10 * time.Millisecond)
}

func main() {
	const tasks = 100000
	const workers = 50

	start := time.Now()

	jobs := make(chan int, 1000) // буфер, чтобы не блокироваться
	var wg sync.WaitGroup

	// создаём 50 воркеров
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				fetch(id)
			}
		}()
	}

	// отправляем задачи
	for i := 0; i < tasks; i++ {
		jobs <- i
	}
	close(jobs)

	wg.Wait()

	fmt.Println("Total time (worker pool):", time.Since(start))
}

//
//func fetch(i int) {
//	time.Sleep(10 * time.Millisecond) // быстрая имитация работы
//}
//
//func main() {
//	const tasks = 100000
//	const parallel = 50
//
//	start := time.Now()
//
//	sem := make(chan struct{}, parallel)
//	var wg sync.WaitGroup
//
//	for i := 0; i < tasks; i++ {
//		wg.Add(1)
//		go func(id int) {
//			defer wg.Done()
//			sem <- struct{}{}
//			defer func() { <-sem }()
//
//			fetch(id)
//		}(i)
//	}
//
//	wg.Wait()
//
//	fmt.Println("Total time (semaphore):", time.Since(start))
//}

//func fetch(url string) {
//	time.Sleep(500 * time.Millisecond) // имитация скачивания
//}
//
//func main() {
//	urls := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
//
//	start := time.Now()
//
//	jobs := make(chan string)
//	var wg sync.WaitGroup
//
//	// создаём 3 воркера
//	for w := 0; w < 3; w++ {
//		wg.Add(1)
//		go func() {
//			defer wg.Done()
//			for url := range jobs {
//				fetch(url)
//				_ = url // чтобы компилятор не ругался
//			}
//		}()
//	}
//
//	// отправляем задачи
//	for _, url := range urls {
//		jobs <- url
//	}
//	close(jobs)
//
//	wg.Wait()
//
//	fmt.Println("Total time (worker pool):", time.Since(start))
//}

//func fetch(url string) {
//	time.Sleep(500 * time.Millisecond) // имитация скачивания
//}
//
//func main() {
//	urls := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
//
//	start := time.Now()
//
//	sem := make(chan struct{}, 3) // максимум 3 одновременных задачи
//	var wg sync.WaitGroup
//
//	for _, url := range urls {
//		wg.Add(1)
//		go func(u string) {
//			defer wg.Done()
//			sem <- struct{}{} // заняли слот
//			defer func() { <-sem }()
//
//			fetch(u)
//		}(url)
//	}
//
//	wg.Wait()
//
//	fmt.Println("Total time (semaphore):", time.Since(start))
//}

//func main() {
//	wh := Wh{}
//
//	worker := NewWorker(wh)
//	wg := &sync.WaitGroup{}
//
//	for i := 0; i < 20; i++ {
//		wg.Add(1)
//		go func() {
//			defer wg.Done()
//			num := worker.Do(i)
//			fmt.Println(num)
//
//		}()
//	}
//
//	wg.Wait()
//
//}
//
//type Wh struct {
//}
//
//func (w Wh) getNumberOfAvailableStocks(itemID int) int {
//	time.Sleep(2 * time.Second)
//	return itemID * 2
//}
//
//type WarehouseFacade interface {
//	getNumberOfAvailableStocks(itemID int) int
//}
//
//type Worker struct {
//	WarehouseFacade WarehouseFacade
//	sem             chan struct{}
//}
//
//func NewWorker(w WarehouseFacade) *Worker {
//	sem := make(chan struct{}, 10)
//	return &Worker{w, sem}
//}
//
//func (w Worker) Do(whsId int) int {
//	defer func() {
//		<-w.sem
//	}()
//	w.sem <- struct{}{}
//	return w.WarehouseFacade.getNumberOfAvailableStocks(whsId)
//}
