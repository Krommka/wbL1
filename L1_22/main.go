package main

import (
	"fmt"
	"math"
	"wb_l1/L1_22/bigMath"
)

func main() {
	a := math.MaxInt64
	b := -1
	fmt.Println("a= ", a)
	fmt.Println("b= ", b)

	sum, err := bigMath.Add(int64(a), int64(b))
	if err != nil {
		fmt.Println("error of sum:", err)
	} else {
		fmt.Println("Sum is ", sum)
	}

	dif, err := bigMath.Sub(int64(a), int64(b))
	if err != nil {
		fmt.Println("error of dif:", err)
	} else {
		fmt.Println("Dif is ", dif)
	}

	pr, err := bigMath.Mul(int64(a), int64(b))
	if err != nil {
		fmt.Println("error of product:", err)
	} else {
		fmt.Println("Product is ", pr)
	}

	quotient, err := bigMath.Div(int64(a), int64(b))
	if err != nil {
		fmt.Println("error of quotient:", err)
	} else {
		fmt.Println("quotient is ", quotient)
	}

}
