package main

import (
	"fmt"
	"time"
)

// Struct is data grouping mechanism..... diffrent types of data intoone piece of data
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

	outputUserDetails(user)
}

func outputUserDetails(u User) {
	fmt.Println(u.FirstName, u.LastName, u.Birthdate, u.createdAt)
}

func getUserData(promptText string) (value string) {
	fmt.Print(promptText)
	fmt.Scan(&value)
	return
}
