package main

import "fmt"

func main() {
	fmt.Println("Hello, Map World!")

	// Creating a map to store student grades <--> number
	grades := make(map[string]int)

	grades["Alice"] = 90
	grades["Bob"] = 85
	grades["Charlie"] = 92
	grades["Diana"] = 88
	fmt.Println("Grades:", grades)
	fmt.Println("Alice's grade:", grades["Alice"])

	grades["Bob"] = 95 // Update Bob's grade
	fmt.Println("Updated Grades:", grades)

	delete(grades, "Bob") // Remove Bob's grade

	fmt.Println("After deletion, Grades:", grades)

	grade, isExist := grades["Bob"]

	fmt.Println("Does Bob's grade exist?", isExist)
	fmt.Println("Bob's grade:", grade)

	for index, grade := range grades {
		fmt.Println("Student:", index, "Grade:", grade)
	}
}
