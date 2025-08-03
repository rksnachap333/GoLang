package main

import "fmt"

func main() {
	fmt.Println("Errorr Handling in Go")

	ans, error := divide(10, 0)
	if error != nil {
		fmt.Println("Error occurred:", error)
	}
	fmt.Println("Result of division:", ans)
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero is not allowed")
	}
	return a / b, nil
}
