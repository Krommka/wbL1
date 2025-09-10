package main

import "fmt"

func main() {
	data := "snow dog sun"
	fmt.Println(Turner(data))
}

func Turner(data string) string {
	input := []rune(data)
	reverser(input, 0, len(input)-1)
	left := 0
	for i := 0; i < len(input)-1; i++ {
		if input[i] == ' ' {
			reverser(input, left, i-1)
			left = i + 1
		}
	}
	reverser(input, left, len(input)-1)

	return string(input)
}

func reverser(data []rune, left, right int) {
	for left < right {
		data[left], data[right] = data[right], data[left]
		left++
		right--
	}
}
