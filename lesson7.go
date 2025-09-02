package main

import "fmt"

func lesson7() {
	x := 0

	//aqui siempre se usa el for
	for x < 2 {
		fmt.Println(x)
		x++
	}

	for i := 0; i < 2; i++ {
		fmt.Println(i)
	}

	names := []string{"Camilo", "Juan", "Pedro"}

	for i := 0; i < len(names); i++ {
		fmt.Println(names[i])
	}

	for index, value := range names {
		fmt.Println(index, value)
	}

	for index := range names {
		fmt.Println(index)
	}

	for _, value := range names {
		fmt.Println(value)
		value = "Camila" // esto no cambia el valor de la variable, ya que es una copia
	}

	fmt.Println(names)
}