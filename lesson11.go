package main

import "fmt"

var score  = 99.5

func lesson11() {
	sayHello("Camilo")

	for _, value := range points {
		fmt.Println(value)
	}

	showScore()
}

// para que corra en la consola tenemos que decir go run lesson11.go greetings.go
// ya que esto llama a las funciones de greetings.go