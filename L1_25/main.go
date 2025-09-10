package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Now()
	mySleep(1 * time.Second)
	fmt.Println("Time elapsed: ", time.Since(start))
	start = time.Now()
	mySleep2(1 * time.Second)
	fmt.Println("Time elapsed2: ", time.Since(start))
}

func mySleep(duration time.Duration) {
	end := time.Now().Add(duration)
	for time.Now().Before(end) {
	}
}

func mySleep2(duration time.Duration) {
	<-time.After(duration)
}
