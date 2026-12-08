package main

import "fmt"

func main() {
	var accountBalance float64 = 1000

	outputText("Welcome to Go Bank!")
	outputText("What do you want to do?")
	outputText("1. Check balance")
	outputText("2. Deposit money")
	outputText("3. Withdraw money")
	outputText("4. Exit")

	choice := textInputOutput("Enter your choice: ")

	if choice == 1 {
		fmt.Println("Your balance is: ", accountBalance)
	} else if choice == 2 {
		depositAmount := textInputOutput("Enter amount to deposit: ")
		accountBalance += depositAmount
		fmt.Println("Your new balance is: ", accountBalance)
	} else if choice == 3 {
		withdrawAmount := textInputOutput("Enter amount to withdraw: ")
		if withdrawAmount <= accountBalance {
			accountBalance -= withdrawAmount
			fmt.Println("Your new balance is: ", accountBalance)
		} else {
			outputText("Insufficient funds!")
		}
	} else {
		outputText("Exiting the program. Thank you for using Go Bank!")
	}
}

func outputText(text string) {
	fmt.Println(text)
}

func textInputOutput(prompt string) (input float64) {
	fmt.Print(prompt)
	fmt.Scan(&input)
	return
}
