package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	fmt.Println("We are learning JSON in GoLang")

	var person = Person{
		Name:    "John Doe",
		Age:     30,
		IsAdult: true,
	}

	fmt.Printf("Person Struct: %+v\n", person)

	//Marshaling or encoding the struct to JSON
	jsonData, error := json.Marshal(person)

	if error != nil {
		fmt.Println("Error marshalling JSON:", error)
		return
	}
	fmt.Printf("JSON Data: %s\n", string(jsonData))

	//Unmarshaling or decoding JSON back to struct
	var person1 Person
	error = json.Unmarshal(jsonData, &person1)

	if error != nil {
		fmt.Println("Error unmarshalling JSON:", error)
		return
	}

	fmt.Printf("Decoded Person Struct: %+v\n", person1)
}

type Person struct {
	Name    string `json:"name"`
	Age     int    `json:"age"`
	IsAdult bool   `json:"is_adult"`
}
