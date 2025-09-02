package main

import "fmt"

func lesson4() {

	//Print
	fmt.Print("Hello, ")
	fmt.Print("World! \n")
	fmt.Print("Hello, World! \n")

	//Println
	fmt.Println("Hello, World!")


	//printf formatted strings
	
	age := 25
	name := "Camilo"

	// Usando Printf Hay diferentes %, como %v que es el valor, %T que es el tipo, 
	// %t que es el booleano, %f que es el float, %b que es el binario, %o que es el octal, %x que es el hexadecimal
	fmt.Printf("my age is %v, my name is %v \n", age, name)
	fmt.Printf("my age is %T, my name is %T \n", age, name)
	fmt.Printf("your score is %f \n", 1.2)
	fmt.Printf("your score is %0.2f \n", 1.2)

	// Sprintf save formatted strings
	str := fmt.Sprintf("my age is %v, my name is %v \n", age, name)
	fmt.Println(str)

}
