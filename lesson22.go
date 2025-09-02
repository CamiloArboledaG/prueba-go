package main

import (
	"fmt"
	"math"
)

// shape interface
type shape interface {
	area() float64
	circumf() float64
}

type square struct {
	length float64
}

type circle struct {
	radius float64
}

// square methods
func (s square) area() float64 {
	return s.length * s.length
}
func (s square) circumf() float64 {
	return 4 * s.length
}

// circle methods
func (c circle) area() float64 {
	return math.Pi * c.radius * c.radius
}
func (c circle) circumf() float64 {
	return 2 * math.Pi * c.radius
}

func printShape(s shape) {
	fmt.Println(s.area())
	fmt.Println(s.circumf())
}

func main() {
	s := square{length: 10}
	c := circle{radius: 5}

	printShape(s)
	printShape(c)
}
