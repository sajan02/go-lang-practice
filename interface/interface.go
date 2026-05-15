package main

import "math"

type shape interface {
	area() float64
	perimeter() float64
}

type square struct {
	sideLength float64
}

func (s square) area() float64 {
	return s.sideLength * s.sideLength
}

func (s square) perimeter() float64 {
	return 4 * s.sideLength
}

type circle struct {
	radius float64
}

func (c circle) area() float64 {
	return 3.14 * c.radius * c.radius
}

func (c circle) perimeter() float64 {
	return 2 * 3.14 * c.radius
}

func printShapeInfo(s shape) {
	println("Area:", math.Round(s.area()*100)/100)
	println("Perimeter:", math.Round(s.perimeter()*100)/100)
}
