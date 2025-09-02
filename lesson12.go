package main

import "fmt"

func lesson12() {

	menu := map[string]float64{
		"Hamburguer": 10.5,
		"Pizza":      12.5,
		"Pasta":      15.5,
	}

	fmt.Println(menu)
	fmt.Println(menu["Hamburguer"])

	// looping maps
	for key, value := range menu {
		fmt.Println(key, "-", value)
	}
	
	// ints as key type

	phonebook := map[int]string{
		102: "Camilo",
		202: "Juan",
		302: "Pedro",
	}

	fmt.Println(phonebook)
	fmt.Println(phonebook[102])

	phonebook[402] = "Camila"
	fmt.Println(phonebook)

}