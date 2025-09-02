package main

import "fmt"

func updateName(name string) string {
	name = "Camila"
	return name
}

func updateNamePointer(name *string) {
	*name = "Camila"
}

func updateMenu(y map[string]float64) {
	y["Hamburguer"] = 11.5
}

func lesson13() {
	// group A types  => strings, ints, bools, floats, arrays, structs

	// El nombre seguira siendo Camilo porque el valor de updateName es una copia, no el original
	name := "Camilo"
	updateName(name)
	fmt.Println(name)

	
	// group B types  => maps, slices, channels, functions

	// En el caos del group b el valor de updateMenu es el original, no una copia
	// y esto pasa con el map porque la copia es del puntero, no de los valores
	menu := map[string]float64{
		"Hamburguer": 10.5,
		"Pizza":      12.5,
		"Pasta":      15.5,
	}

	fmt.Println(menu)
	updateMenu(menu)
	fmt.Println(menu)

	// Group A => Non-pointer values
	// Group B => Pointer Wrapper values


	// & => Address of
	// * => Value of
	m := &name
	fmt.Println(m)

	// Para tener un comportamiento diferente para el grupo a, usamos el puntero
	fmt.Println(name)
	updateNamePointer(m)
	fmt.Println(name)
}