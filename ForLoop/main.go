package main

import "fmt"

func main() {
	fmt.Println("Hello, For loop World!")

	for i := 0; i < 5; i++ {
		fmt.Println("Iteration:", i)
	}

	counter := 0
	for {
		fmt.Println("Counter:", counter)
		if counter == 10 {
			break
		}
		counter++
	}

	numbers := []int{1, 2, 3, 4, 5}
	for index, value := range numbers {
		fmt.Printf("Index: %d, Value: %d\n", index, value)
	}

	data := "Rajesh Kumar Singh"

	for index, char := range data {
		fmt.Printf("Character at index %d: %c\n", index, char)
	}
}
