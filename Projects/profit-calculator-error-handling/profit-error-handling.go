package main

import (
	"errors"
	"fmt"
	"os"
)

/*
Goals
 1. Validate user input
    => Show error message & exit if invalid input is provided
    - No negative numbers
    - Not 0
 2. Store calculated results into file
*/

const resultFile = "results.txt"

func writeResultToFile(ebt, profit, ratio float64) {
	resultText := fmt.Sprintf("EBT: %.2f, Profit: %.2f, Ratio: %.2f", ebt, profit, ratio)
	os.WriteFile(resultFile, []byte(resultText), 0644)
}
func main() {

	revenue, err := textInputOutput("Enter Revenue: ")
	if err != nil {
		fmt.Println(err)
		return
	}
	expenses, err := textInputOutput("Enter Expenses: ")
	if err != nil {
		fmt.Println(err)
		return
	}
	taxRate, err := textInputOutput("Enter Tax Rate: ")
	if err != nil {
		fmt.Println(err)
		return
	}

	ebt, profit, ratio := calculateFinancials(revenue, expenses, taxRate)

	fmt.Println("EBT: ", ebt)
	fmt.Println("Profit: ", profit)
	fmt.Println("Ratio: ", ratio)
	writeResultToFile(ebt, profit, ratio)
}

func textInputOutput(prompt string) (float64, error) {
	var input float64
	fmt.Print(prompt)
	fmt.Scan(&input)

	if input <= 0 {
		return 0, errors.New("input cannot be zero or negative")
	}
	return input, nil
}

func calculateFinancials(revenue, expenses, taxRate float64) (ebt, profit, ratio float64) {
	ebt = revenue - expenses
	profit = ebt * (1 - taxRate/100)
	ratio = ebt / profit
	return
}
