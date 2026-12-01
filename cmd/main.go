package main

import "fmt"

type Point struct {
	X int
	Y int
}

func newPoint(x, y int) *Point {
	p := Point{X: x, Y: y}

	return &p
}

func main() {
	total := 0
	for i := 0; i < 10; i++ {
		p := newPoint(i, i+1)
		total += p.X + p.Y
		// fmt.Printf("Point: (%d, %d), Total: %d\n", p.X, p.Y, total)
	}
	fmt.Println("total", total)
}
