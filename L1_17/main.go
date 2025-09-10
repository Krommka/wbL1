package main

import (
	"fmt"
	"sort"
)

func main() {
	sl := []int{-4, 3, 73, 657, -345, 0, 1, 23, 93}
	sort.Ints(sl)
	fmt.Println(sl)
	fmt.Println(binarySearch(1, sl))

}

func binarySearch(desired int, data []int) int {
	left, right := 0, len(data)-1

	for left <= right {
		mid := left + (right-left)/2

		if data[mid] == desired {
			return mid
		} else if data[mid] < desired {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return -1
}
