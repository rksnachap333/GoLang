package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello, World! using defer keyword")

	fmt.Println("Starting of the main function")
	defer fmt.Println("Middele of the main function 111")
	defer fmt.Println("Middele of the main function 222")
	defer fmt.Println("Middele of the main function 333")
	fmt.Println("End of the main function")
}
