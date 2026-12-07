package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate float64 = 2.5
	var investAmount float64 = 1000
	var years float64 = 10.0
	var interestRate float64 = 5.5

	futureValue := investAmount * math.Pow(1+interestRate/100, years)
	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)
	fmt.Println(futureValue)
	fmt.Println(futureRealValue)
}
