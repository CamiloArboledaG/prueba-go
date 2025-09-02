package main

import "fmt"

func lesson8() {
	age := 25

	fmt.Println(age <= 50)
	fmt.Println(age >= 50)
	fmt.Println(age == 50)
	fmt.Println(age != 50)

	if age < 50 {
		fmt.Println("Age is less than 50")
	} else if age == 50 {
		fmt.Println("Age is equal to 50")
	} else {
		fmt.Println("Age is greater than 50")
	}

	names := []string{"Yuan","Camilo", "Juan", "Pedro", "Camila"}

	for _, name := range names {
		if name == "Camilo" {
			fmt.Println("Its me")
			continue
		}

		if name == "Pedro" {
			fmt.Println("Its Pedro")
			break
		}
		fmt.Println(name)
	}
}
