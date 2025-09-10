package main

import "fmt"

func main() {
	a := []int{1, 2, 3, 1}
	b := []int{2, 3, 4, 7}

	mp := make(map[int]bool)

	for _, i := range a {
		mp[i] = true
	}

	for _, i := range b {
		if _, ok := mp[i]; ok {
			fmt.Printf("%d ", i)
		}
	}
}
