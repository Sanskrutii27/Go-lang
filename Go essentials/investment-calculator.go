package main

import (
	"fmt"
	"math"
)

func main() {
	var investAmount = 1000
	var interestRate = 5.5
	var years = 10

	var futureValue = float64(investAmount) * math.Pow(1+interestRate/100, float64(years))
	fmt.Println(futureValue)
}
