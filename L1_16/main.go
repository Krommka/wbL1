package main

import "fmt"

func main() {
	sl := []int{6, 4, -93, 9, -43, 10, 0, -9, 45, 8, 6}
	QuickSort(sl)
	fmt.Println(sl)

}

func QuickSort(data []int) {
	sortPart(data, 0, len(data)-1)
}

func sortPart(data []int, lo, hi int) {
	if lo < hi {
		pivot := partition(data, lo, hi)
		sortPart(data, lo, pivot-1)
		sortPart(data, pivot+1, hi)
	}
}

func partition(data []int, lo, hi int) int {
	pivot := data[hi]
	i := lo - 1
	for j := lo; j < hi; j++ {
		if data[j] <= pivot {
			i++
			data[j], data[i] = data[i], data[j]
		}
	}
	data[i+1], data[hi] = data[hi], data[i+1]
	return i + 1
}
