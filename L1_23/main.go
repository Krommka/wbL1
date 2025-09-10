package main

import (
	"fmt"
	"time"
)

func main() {
	length := 10000
	sl := make([]int, length)
	for i := 1; i < length; i++ {
		sl[i] = i
	}
	start := time.Now()
	sl = DeleteByIndexV1(sl, 10)
	fmt.Printf("Version without leaking: %v. Length: %d\n", time.Since(start), len(sl))

	start = time.Now()
	sl = DeleteByIndexV2(sl, 10)
	fmt.Printf("Version with copy: %v. Last element remains. Length: %d\n", time.Since(start), len(sl))

	start = time.Now()
	sl = DeleteByIndexV3(sl, 10)
	fmt.Printf("Version, if order doesn't matter: %v. Last element remains. Length: %d\n", time.Since(start), len(sl))

}
func DeleteByIndexV1(data []int, index int) []int {
	if index < 0 || index >= len(data) {
		return data
	}
	res := make([]int, len(data)-1)
	copy(res, data[:index])
	copy(res[index:], data[index+1:])
	return res
}

func DeleteByIndexV2(data []int, index int) []int {
	if index < 0 || index >= len(data) {
		return data
	}
	copy(data[index:], data[index+1:])
	return data[:len(data)-1]
}

func DeleteByIndexV3(data []int, index int) []int {
	if index < 0 || index >= len(data) {
		return data
	}
	data[index], data[len(data)-1] = data[len(data)-1], data[index]
	return data[:len(data)-1]
}
