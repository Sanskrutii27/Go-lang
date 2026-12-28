package main

import "fmt"

func main() {
	// 1) Create a new array (!) that contains three hobbies you have
	// 		Output (print) that array in the command line.
	hobbies := [3]string{"Sports", "Cooking", "Reading"}
	fmt.Println("hobbies: ", hobbies)

	// 2) Also output more data about that array:
	//		- The first element (standalone)
	//		- The second and third element combined as a new list
	fmt.Println("The first element: ", hobbies[0])
	fmt.Println("The second and third element combined as a new list: ", hobbies[1:3])

	// 3) Create a slice based on the first element that contains
	//		the first and second elements.
	//		Create that slice in two different ways (i.e. create two slices in the end)
	mainHobbies := hobbies[:2]
	fmt.Println("mainHobbies: ", mainHobbies)

	// 4) Re-slice the slice from (3) and change it to contain the second
	//		and last element of the original array.
	fmt.Println("cap main element", cap(mainHobbies))

}
