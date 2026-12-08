package main

import "fmt"

func main() {

	revenue := textInput("Enter Revenue: ")
	expenses := textInput("Enter Expenses: ")
	taxRate := textInput("Enter Tax Rate: ")

	ebt, profit, ratio := calculateFinancials(revenue, expenses, taxRate)

	fmt.Println("EBT: ", ebt)
	fmt.Println("Profit: ", profit)
	fmt.Println("Ratio: ", ratio)
}

func textInput(prompt string) (input float64) {
	fmt.Print(prompt)
	fmt.Scan(&input)
	return
}

func calculateFinancials(revenue, expenses, taxRate float64) (ebt, profit, ratio float64) {
	ebt = revenue - expenses
	profit = ebt * (1 - taxRate/100)
	ratio = ebt / profit
	return
}
