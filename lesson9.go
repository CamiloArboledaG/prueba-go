package main

import (
	"fmt"
	"math"
)

func sayGreeting(name string) {
	fmt.Printf("Hello %v \n", name)
}

func sayBye(name string) {
	fmt.Printf("Bye %v \n", name)
}

func cycleNames(names []string, callback func(string)) {
	for _, name := range names {
		callback(name)
	}
}

func circleArea(radius float64) float64 {
	return math.Pi * radius * radius
}

func lesson9() {
	// sayGreeting("Camilo")
	// sayBye("Camilo")

	cycleNames([]string{"Camilo", "Juan", "Pedro"}, sayGreeting)
	cycleNames([]string{"Camilo", "Juan", "Pedro"}, sayBye)

	a1 := circleArea(10.5)
	a2 := circleArea(20.5)
	fmt.Println(a1)
	fmt.Println(a2)
	fmt.Printf("Area of circle with radius 10.5 is %0.2f\n", a1)
	fmt.Printf("Area of circle with radius 20.5 is %0.2f\n", a2)
}
