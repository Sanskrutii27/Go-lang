package main

import "fmt"

func main() {
	age := 30
	var agePointer *int // declare a pointer variable of type int
	agePointer = &age   // store the address of age variable in agePointer

	fmt.Println("Age: ", age)
	fmt.Println("Address of age variable: ", agePointer)
	fmt.Println("Value stored at the address of age variable: ", *agePointer) // dereference the pointer to get the value stored at that address
	fmt.Println("Adult years: ", getAdultYears(agePointer))
}

func getAdultYears(age *int) int {
	return *age - 18
}
