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

func (u *User) outputUserDetails() { //receiver argument is of type User
	fmt.Println(u.FirstName, u.LastName, u.Birthdate, u.createdAt)
}

func (u *User) clearUserDetails() { //receiver argument is of type User
	u.FirstName = ""
	u.createdAt = time.Time{}
	u.Birthdate = ""
}

func main() {
	var user User = User{
		FirstName: getUserData("Please enter your first name: "),
		LastName:  getUserData("Please enter your last name: "),
		Birthdate: getUserData("Please enter your birthdate (MM/DD/YYYY): "),
		createdAt: time.Now(),
	}

	user.outputUserDetails() // call the method on the user variable
	user.clearUserDetails()  // call the method on the user variable
	user.outputUserDetails() // call the method on the user variable
}

func getUserData(promptText string) (value string) {
	fmt.Print(promptText)
	fmt.Scan(&value)
	return
}
