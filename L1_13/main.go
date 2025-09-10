package main

import "fmt"

func main() {

	a, b := 1, 2
	fmt.Printf("a = %d, b = %d\n", a, b)
	b, a = a, b
	fmt.Printf("a = %d, b = %d\n", a, b)

	c, d := 30, 65
	fmt.Printf("c = %d, d = %d\n", c, d)
	c += d
	d = c - d
	c -= d
	fmt.Printf("c = %d, d = %d\n", c, d)

	i, j := 44, 33
	fmt.Printf("i = %d, j = %d\n", i, j)
	i = i ^ j
	j = j ^ i
	i = i ^ j
	fmt.Printf("i = %d, j = %d\n", i, j)

}
