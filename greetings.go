package main

//si estamos en el mismo paquete no es necesario exportar, ya todo esta disponible.

import "fmt"

var points = []int{20, 90, 50, 60, 70}

func sayHello(n string) {
	fmt.Println("Hello", n)
}

func showScore() {
	fmt.Println(score)
}