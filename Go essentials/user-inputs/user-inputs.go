package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate float64 = 2.5
	var investAmount float64
	var years float64
	var interestRate float64

	fmt.Print("Enter Investment Amount: ")
	fmt.Scan(&investAmount)
	fmt.Print("Enter Number of Years: ")
	fmt.Scan(&years)
	fmt.Print("Enter Interest Rate: ")
	fmt.Scan(&interestRate)

	futureValue := investAmount * math.Pow(1+interestRate/100, years)
	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)

	fmt.Println("Future Value: ", futureValue)
	fmt.Println("Future Real Value: ", futureRealValue)
}
