package main

import "fmt"

func main() {
	fmt.Println("Hello, Structure World!")

	var Person1 Person
	Person1.FirstName = "John"
	Person1.LastName = "Doe"
	Person1.Age = 30

	fmt.Printf("Person1: %+v\n", Person1)

	var Person2 Person = Person{
		FirstName: "Jane",
		LastName:  "Smith",
		Age:       25,
	}

	fmt.Printf("Person2: %+v\n", Person2)

	var Employee1 Employee
	Employee1.Emp_Person = Person{
		FirstName: "Alice",
		LastName:  "Johnson",
		Age:       28,
	}
	Employee1.Emp_Contact = Contact{
		Email: "contact@gmail.com",
		Phone: "123-456-7890",
	}

	Employee1.Emp_Address = Address{
		Street: "123 Main St",
		City:   "Anytown",
		State:  "CA",
	}

	fmt.Printf("Employee1: %+v\n", Employee1)
}

type Employee struct {
	Emp_Person  Person
	Emp_Contact Contact
	Emp_Address Address
}

type Person struct {
	FirstName string
	LastName  string
	Age       int
}

type Contact struct {
	Email string
	Phone string
}

type Address struct {
	Street string
	City   string
	State  string
}
