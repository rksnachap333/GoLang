package main

import "fmt"

func main() {
	fmt.Println("Hello, Array World!")
	var name [5]string
	name[0] = "Alice"
	name[1] = "Bob"
	fmt.Println("Names in the array:", name)

	var numbers = [5]int{1, 2, 3, 4, 5}
	fmt.Println("Numbers in the array:", numbers)

	fmt.Println("Length of the numbers array:", len(numbers))

	var prices [5]int
	fmt.Println("Prices in the array before initialization:", prices)

}
