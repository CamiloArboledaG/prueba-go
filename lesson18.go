package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getInput(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	input, err := reader.ReadString('\n')

	return strings.TrimSpace(input), err
}

func createBill() bill {
	reader := bufio.NewReader(os.Stdin)
	name, _ := getInput(reader, "Create a new bill name: ")
	
	b := newBill(name)

	fmt.Println("Created bill named - ", b.name)

	return b
}

func promptOptions(bill bill) {
	reader := bufio.NewReader(os.Stdin)
	
	Opts, _ := getInput(reader, "Choose an option (a - add item, t - add tip, s - save bill): ")

	switch Opts {
		case "a":
			name, _ := getInput(reader, "Item name: ")
			price, _ := getInput(reader, "Item price: ")

			p, err := strconv.ParseFloat(price, 64)
			if err != nil {
				fmt.Println("Invalid price")
				promptOptions(bill)
			}
			bill.addItem(name, p)
			
			fmt.Println("Item added", name, price)
			promptOptions(bill)
		case "t":
			tip, _ := getInput(reader, "Tip amount: ")

			
			t, err := strconv.ParseFloat(tip, 64)
			if err != nil {
				fmt.Println("Invalid tip")
				promptOptions(bill)
			}
			bill.updateTip(t)

			fmt.Println("Tip added", tip)
			promptOptions(bill)
		case "s":
			bill.save()
			fmt.Println("Saved bill to file")
		default:
			fmt.Println("Invalid option")
			promptOptions(bill)
	}
}

func lesson18() {
	mybill := createBill()

	promptOptions(mybill)

	fmt.Println(mybill)
}