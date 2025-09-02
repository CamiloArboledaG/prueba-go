package main

import "fmt"

func lesson2() {
	fmt.Println("Hello, World!")

	//strings

	var nameOne string = "Camilo"
	// puede inferir el tipo sin pedir el string
	var nameTwo = "Camilo"

	// Otra forma es con :=, pero solo se puede usar en el scope de la funcion
	nameThree := "Camilo"
	
	fmt.Println(nameOne)
	fmt.Println(nameTwo)
	fmt.Println(nameThree)

	// numeros

	var ageOne int = 302
	var ageTwo = 30
	ageThree := 30
	fmt.Println(ageOne)
	fmt.Println(ageTwo)
	fmt.Println(ageThree)

	// si usamos uint significa que no usamos numeros negativos
	var ageFour uint = 30
	fmt.Println(ageFour)

	// tambien podemos usar float
	var ageFive float64 = 30.2
	ageSix := 30.2
	fmt.Println(ageFive)
	fmt.Println(ageSix)

	// booleanos

	var isOne bool = true
	var isTwo = true
	isThree := true
	fmt.Println(isOne)
	fmt.Println(isTwo)
	fmt.Println(isThree)
}