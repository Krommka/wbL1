package main

import (
	"fmt"
	"wb_l1/L1_24/point"
)

func main() {
	x1 := 0.5
	y1 := 0.0
	x2 := 1.0
	y2 := 0.0
	p1 := point.NewPoint(x1, y1)
	p2 := point.NewPoint(x2, y2)
	fmt.Printf("For point 1(%.2f,%.2f) and point 2(%.2f, %.2f) distance is %.4f",
		x1, y1, x2, y2, p1.Distance(p2))
}
