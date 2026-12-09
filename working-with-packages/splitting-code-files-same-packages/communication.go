package main

import "fmt"

func outputText(text string) {
	fmt.Println(text)
}

func textInputOutput(prompt string) (input float64) {
	fmt.Print(prompt)
	fmt.Scan(&input)
	return
}
func presentOptions() {
	outputText("What do you want to do?")
	outputText("1. Check balance")
	outputText("2. Deposit money")
	outputText("3. Withdraw money")
	outputText("4. Exit")
}
