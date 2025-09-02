package main

import (
	"fmt"
	"strings"
)

func getInitials(name string) (string, string) {
	s := strings.ToUpper(name)
	names := strings.Split(s, " ")

	var initials []string
	for _, value := range names {
		initials = append(initials, value[:1])
	}
	
	if len(initials) > 1 {
		return initials[0], initials[1]
	}
	return initials[0], "_"
}

func lesson10() {
	fn1, sn1 := getInitials("Camilo Arboleda")
	fmt.Println(fn1, sn1)

	
	fn2, sn2 := getInitials("Camilo")
	fmt.Println(fn2, sn2)
}
