package main

import (
	"fmt"

	"github.com/struct-embading/user"
)

func main() {
	userFirstName := getUserData("Please enter your first name: ")
	userLastName := getUserData("Please enter your last name: ")
	userBirthdate := getUserData("Please enter your birthdate (MM/DD/YYYY): ")

	var appUser *user.User

	appUser, err := user.NewUser(userFirstName, userLastName, userBirthdate)

	if err != nil {
		fmt.Println(err)
		return
	}

	appUser.OutputUserDetails()
	appUser.ClearUserName()
	appUser.OutputUserDetails()

	var appAdmin *user.Admin

	adminFirstName := getUserData("Please enter admin first name: ")
	adminLastName := getUserData("Please enter admin last name: ")
	adminBirthdate := getUserData("Please enter admin birthdate (MM/DD/YYYY): ")
	adminEmail := getUserData("Please enter admin email: ")
	adminPassword := getUserData("Please enter admin password: ")

	appAdmin, err = user.NewAdmin(adminFirstName, adminLastName, adminBirthdate, adminEmail, adminPassword)

	if err != nil {
		fmt.Println(err)
		return
	}

	appAdmin.OutputUserDetails()
	appAdmin.ClearUserName()
	appAdmin.OutputUserDetails()
}

func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string
	fmt.Scanln(&value)
	return value
}
