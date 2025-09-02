package main

import "fmt"

func lesson5() {

	ages2 := [3]int{1, 2, 3}
	fmt.Println(ages2, len(ages2))

	names := [3]string{"Camilo", "Juan", "Pedro"}
	names[1] = "Camila"
	fmt.Println(names, len(names))

	//slices use arrays under the hood
	// si no ponemos un numero en el [] es un slice, si ponemos un numero es un array
	// un slice siginifica que es un array dinamico
	scores := []int{1, 2, 3}
	scores[0] = 2
	scores = append(scores, 4)
	fmt.Println(scores, len(scores))

	//slice ranges
	ages := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	// En este caso se incluye la posicion 1 y la 2. La 3 no se incluye
	fmt.Println(ages[1:3])
	// puedo solocar el inicio pero no el final
	fmt.Println(ages[1:])
	// puedo solocar el final pero no el inicio
	fmt.Println(ages[:3])

	ages = append(ages[:3], 11)
	fmt.Println(ages)
}
