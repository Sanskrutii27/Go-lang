package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

/*
Go has only one looping construct,
the for loop. The for loop can be used in several ways,including
as a traditional for loop, a while loop, and an infinite loop
*/

const accountBalanceFile = "balance.txt"

func writeBalanceToFile(balance float64) {
	balanceText := fmt.Sprint(balance) // store only the number so ParseFloat can read it back
	os.WriteFile(accountBalanceFile, []byte(balanceText), 0644)

}

func getBalanceFromFile() (float64, error) {
	data, err := os.ReadFile(accountBalanceFile)
	if err != nil {
		return 0, errors.New("Failed to find balance file.")
	}
	balanceText := string(data) // convert the byte slice to a string because []byte work with string
	balance, err := strconv.ParseFloat(balanceText, 64)

	if err != nil {
		return 0, errors.New("Failed to parse stored balance value.")
	}

	return balance, nil
}

func main() {
	accountBalance, err := getBalanceFromFile()
	if err != nil {
		fmt.Println("ERROR")
		fmt.Println(err)
		fmt.Println("---------")
		panic("sorry cant continue ahead....") // terminate the program if balance file is not found
	}

	outputText("Welcome to Go Bank!")
	for { // will run infinitely
		outputText("What do you want to do?")
		outputText("1. Check balance")
		outputText("2. Deposit money")
		outputText("3. Withdraw money")
		outputText("4. Exit")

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
				writeBalanceToFile(accountBalance)
			}
		case 3:
			withdrawAmount := textInputOutput("Enter amount to withdraw: ")
			if withdrawAmount <= accountBalance && withdrawAmount > 0 {
				accountBalance -= withdrawAmount
				fmt.Println("Your new balance is: ", accountBalance)
				writeBalanceToFile(accountBalance)
			} else {
				outputText("Enter proper amount to withdraw! It must be greater than zero and less than or equal to your account balance.")
			}
		default:
			outputText("Exiting the program. Thank you for using Go Bank!")
			return // inside a switch, "break" would only exit the switch, not the for loop
		}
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
