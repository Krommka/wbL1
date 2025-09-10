package point

import "math"

type Point struct {
	x, y float64
}

func NewPoint(x, y float64) *Point {
	return &Point{x, y}
}

func (point *Point) Distance(other *Point) float64 {
	return math.Sqrt(math.Pow((point.x-other.x), 2) + math.Pow((point.y-other.y), 2))
}
