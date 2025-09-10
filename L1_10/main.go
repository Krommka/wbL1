package main

import (
	"fmt"
)

func main() {
	input := []float32{-25.4, -27.0, 13.0, 19.0, 15.5, 24.5, -21.0, 32.5, -9, 9, -5, 5}
	res := make(map[int][]float32)

	for i := 0; i < len(input); i++ {
		bound := int(input[i]) - int(input[i])%10
		if _, ok := res[bound]; !ok {
			res[bound] = make([]float32, 0)
		}
		res[bound] = append(res[bound], input[i])

	}
	fmt.Println(res)
}
