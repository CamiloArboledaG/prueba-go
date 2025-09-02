package main

import (
	"fmt"
	"sort"
	"strings"
)

func lesson6() {
	greeting := "Hello friends!"

	fmt.Println(strings.Contains(greeting, "Hello"))

	fmt.Println(strings.ReplaceAll(greeting, "Hello", "Hi"))

	fmt.Println(strings.ToUpper(greeting))

	fmt.Println(strings.Index(greeting, "friends"))

	fmt.Println(strings.Split(greeting, " "))

	ages := []int{31, 22, 233, 44, 155, 66, 77, 688, 99, 100}
	

	sort.Ints(ages)
	fmt.Println(ages)

	index := sort.SearchInts(ages, 25)
	fmt.Println(index)

	names := []string{"Yuan","Camilo", "Juan", "Pedro"}
	
	sort.Strings(names)
	fmt.Println(names)

	index2 := sort.SearchStrings(names, "Camilo")
	fmt.Println(index2)
}