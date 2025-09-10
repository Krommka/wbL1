package main

import "fmt"

func main() {

	sl := []int{1, 2, -3, 48, 555, 5, 7, 10, -10, 0}

	in := make(chan int)
	out := make(chan int)

	go pipeline(in, out)

	go func() {
		defer close(in)
		for _, i := range sl {
			in <- i
		}
	}()

	for i := range out {
		fmt.Println(i)
	}

}

func pipeline(in <-chan int, out chan<- int) {
	defer close(out)
	for v := range in {
		out <- v * 2
	}
}
