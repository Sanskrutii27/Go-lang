package main

/*
Function attached to a struct type is called a method. A method is a function with a special receiver argument.
The receiver appears in its own argument list between the func keyword and the method name.
The receiver can be either a value type or a pointer type.
*/

import (
	"fmt"
	"time"
)

type User struct {
	FirstName string
	LastName  string
	Birthdate string
	createdAt time.Time
}

func main() {
	var user User = User{
		FirstName: getUserData("Please enter your first name: "),
		LastName:  getUserData("Please enter your last name: "),
		Birthdate: getUserData("Please enter your birthdate (MM/DD/YYYY): "),
		createdAt: time.Now(),
	}

	outputUserDetails(&user) // pass the address of the user variable to the function
}

func outputUserDetails(u *User) { // accepts a pointer to a User struct
	fmt.Println(u.FirstName, u.LastName, u.Birthdate, u.createdAt)
}

func getUserData(promptText string) (value string) {
	fmt.Print(promptText)
	fmt.Scan(&value)
	return
}
