package main

import (
	"fmt"
	"os"
)

type bill struct {
	name  string
	items map[string]float64
	tip   float64
}

// make new bills

func newBill(name string) bill {
	b := bill{
		name:  name,
		items: map[string]float64{},
		tip:   0,
	}

	return b
}

//receive functions
//format the bill

// ponineod el parentesis antes del nombre, le decimos que se usa en un bill
// o sea que esta asociada solamente a bill objects
func (b *bill) format() string {
	fs := "Bill breakdown \n"

	var total float64 = 0

	//list items
	for k, v := range b.items {
		fs += fmt.Sprintf("%-25v ...%v \n", k+":", v)
		total += v
	}

	//tip
	fs += fmt.Sprintf("%-25v ...%v \n", "tip:", b.tip)

	// total
	fs += fmt.Sprintf("%-25v ...%0.2f \n", "total:", total + b.tip)

	// se le agrega el %-25v para que el total quede alineado con el resto

	return fs
}

// update tip

func (b *bill) updateTip(tip float64) {
	b.tip = tip
}

// add an item to the bill

//Aquí el puntero es diferente ya que estamos hablando del struct y este solo con ponerle * al inicio no necesito dentro del struct usar el &
func (b *bill) addItem(name string, price float64) {
	b.items[name] = price
}

//save bill
func (b *bill) save() {
	data := []byte(b.format())

	err := os.WriteFile("bills/" + b.name + ".txt", data, 0644)

	if err != nil {
		panic(err)
	}

	fmt.Println("Bill saved successfully")
}