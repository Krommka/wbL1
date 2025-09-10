package main

import "fmt"

func main() {
	word := "главрыба好asdfg"
	fmt.Println(Reverser(word))
}

func Reverser(data string) string {
	source := []rune(data)
	for i, j := 0, len(source)-1; i < j; i, j = i+1, j-1 {
		source[i], source[j] = source[j], source[i]
	}
	return string(source)
}
