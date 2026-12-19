package main

func main() {
	result := add("sans", "kruti")
	println("result is", result)
}

func add[T int | string | float64](a, b T) T {
	return a + b
}
