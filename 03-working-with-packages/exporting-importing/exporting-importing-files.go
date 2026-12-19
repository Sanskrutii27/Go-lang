package main

import (
	"fmt"

	"example.com/exporting-impoting/fileops"
	"github.com/Pallinder/go-randomdata" // third party package to generate random data like phone number, email, etc.
)

/*
Go has only one looping construct,
the for loop. The for loop can be used in several ways,including
as a traditional for loop, a while loop, and an infinite loop
*/

const accountBalanceFile = "balance.txt"

func main() {
	accountBalance, err := fileops.GetFloatFromFile(accountBalanceFile)
	if err != nil {
		outputText("ERROR")
		fmt.Println(err)
		outputText("---------")
		panic("sorry cant continue ahead....") // terminate the program if balance file is not found
	}

	outputText("Welcome to Go Bank!")
	fmt.Println("Phone: ", randomdata.PhoneNumber()) // generate a random phone number for the user

	for { // will run infinitely
		presentOptions()

		choice := textInputOutput("Enter your choice: ")

		switch choice {
		case 1:
			fmt.Println("Your balance is: ", accountBalance)
		case 2:
			depositAmount := textInputOutput("Enter amount to deposit: ")
			if depositAmount <= 0 {
				outputText("Deposit amount must be greater than zero!")
			} else {
				accountBalance += depositAmount
				fmt.Println("Your new balance is: ", accountBalance)
				fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
			}
		case 3:
			withdrawAmount := textInputOutput("Enter amount to withdraw: ")
			if withdrawAmount <= accountBalance && withdrawAmount > 0 {
				accountBalance -= withdrawAmount
				fmt.Println("Your new balance is: ", accountBalance)
				fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
			} else {
				outputText("Enter proper amount to withdraw! It must be greater than zero and less than or equal to your account balance.")
			}
		default:
			outputText("Exiting the program. Thank you for using Go Bank!")
			return // inside a switch, "break" would only exit the switch, not the for loop
		}
	}
}
