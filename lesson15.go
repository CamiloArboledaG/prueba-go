package main

import "fmt"

// En go no usamos clases, usamos structs

func lesson15() {
	mybill := newBill("Camilo's Bill")

	mybill.addItem("Hamburguer", 10.5)
	mybill.addItem("Pizza", 12.5)
	mybill.addItem("Pasta", 15.5)
	
	mybill.updateTip(10)

	fmt.Println(mybill.format())
}