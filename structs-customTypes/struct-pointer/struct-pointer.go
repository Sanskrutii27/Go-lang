package main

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
