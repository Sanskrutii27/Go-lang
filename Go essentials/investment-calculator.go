package main

import (
	"fmt"
	"math"
)

func main() {
	var investAmount float64 = 1000
	var interestRate float64 = 5.5
	var years float64 = 10

	var futureValue = investAmount * math.Pow(1+interestRate/100, years)
	fmt.Println(futureValue)
}
