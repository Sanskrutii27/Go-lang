package main

import "fmt"

func main() {
	var productNames [4]string = [4]string{"A Book"}
	prices := [4]float64{10.99, 9.99, 45.99, 20.0}
	fmt.Println(prices)

	productNames[2] = "A Carpet" // adding delement to 3rd position in an array

	fmt.Println(productNames)

	fmt.Println(prices[2]) // output 3rd element from an array

	featuredPrices := prices[:3]
	fmt.Println("featuredPrices", featuredPrices)

	highlitedPrice := featuredPrices[:2]
	fmt.Println("highlitedPrice", highlitedPrice)

}
