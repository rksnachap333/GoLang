package main

import "fmt"

func main() {
	fmt.Println("Hello, slice World!")

	numbers := []int{1, 2, 3, 4, 5}

	fmt.Println("Numbers in the slice:", numbers)
	fmt.Println("Length of the slice:", len(numbers))

	numbers = append(numbers, 6, 7, 8)

	fmt.Println("Numbers in the slice after appending:", numbers)
	fmt.Println("Length of the slice after appending:", len(numbers))

	ages := make([]int, 3, 10)

	ages = append(ages, 25, 30, 35)

	fmt.Println("Ages in the slice:", ages)
	fmt.Println("Length of the ages slice:", len(ages))
	fmt.Println("Capacity of the ages slice:", cap(ages))
}
