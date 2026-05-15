package main

type shape interface {
	area() float64
}

type triangle struct {
	base   float64
	height float64
}

func (t triangle) area() float64 {
	return 0.5 * t.base * t.height
}

type rectangle struct {
	width  float64
	height float64
}

func (r rectangle) area() float64 {
	return r.width * r.height
}

func printShapeArea(s shape) {
	println("Area:", s.area())
}
