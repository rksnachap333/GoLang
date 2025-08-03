package main

import "fmt"

func main() {
	fmt.Println("Hello, Function World!")
	simpleFunction()
	fmt.Println("Sum of 5 and 3 is:", add(5, 3))
	fmt.Println("Product of 4 and 6 is:", product(4, 6))
}

func simpleFunction() {
	fmt.Println("This is a simple function.")
}

func add(a int, b int) int {
	return a + b
}

func product(a, b int) int {
	return a * b
}
