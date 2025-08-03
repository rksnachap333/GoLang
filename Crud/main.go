package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

type TODO struct {
	USERID    int    `json:"userId"`
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func performGetRequest() {
	url := "https://jsonplaceholder.typicode.com/todos/5"

	resp, err := http.Get(url)

	if err != nil {
		fmt.Println("Error fetching the URL:", err)
		return
	}

	defer resp.Body.Close()
	fmt.Println("Response Status Code:", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		fmt.Println("Error: Received non-200 response status code")
		return
	}

	// data, error := ioutil.ReadAll(resp.Body)

	// if error != nil {
	// 	fmt.Println("Error reading the response body:", error)
	// 	return
	// }
	// fmt.Println("Response Body:", string(data))

	// // Unmarshal the JSON data into a struct
	// var todo TODO
	// error = json.Unmarshal([]byte(data), &todo)

	// if error != nil {
	// 	fmt.Println("Error unmarshalling JSON:", error)
	// 	return
	// }

	// fmt.Printf("Decoded TODO Struct: %+v\n", todo)

	var todo TODO
	error := json.NewDecoder(resp.Body).Decode(&todo)

	if error != nil {
		fmt.Println("Error decoding JSON:", error)
		return
	}

	fmt.Printf("Decoded TODO Struct: %+v\n", todo)
}

func performPostRequest() {

	url := "https://jsonplaceholder.typicode.com/todos"

	var todo = TODO{
		USERID:    6,
		ID:        6,
		Title:     "Learn GoLang",
		Completed: false,
	}

	data, error := json.Marshal(todo)
	if error != nil {
		fmt.Println("Error marshalling JSON:", error)
		return
	}

	// Converting json data to string
	jsonDataString := string(data)

	// converting json string to  reader
	jsonDataStringReader := strings.NewReader(jsonDataString)

	// Making a POST request
	resp, err := http.Post(url, "application/json", jsonDataStringReader)
	if err != nil {
		fmt.Println("Error making POST request:", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("Response Status Code:", resp.StatusCode)
	if resp.StatusCode != http.StatusCreated {
		fmt.Println("Error: Received non-201 response status code")
		return
	}

	data, _ = ioutil.ReadAll(resp.Body)
	fmt.Println("Response Body:", string(data))

}

func performUpdateRequest() {

	url := "https://jsonplaceholder.typicode.com/todos/6"
	var todo = TODO{
		USERID:    6,
		ID:        6,
		Title:     "Rajesh Kumar",
		Completed: false,
	}

	data, error := json.Marshal(todo)
	if error != nil {
		fmt.Println("Error marshalling JSON:", error)
		return
	}

	// Converting json data to string
	jsonDataString := string(data)

	// converting json string to  reader
	jsonDataStringReader := strings.NewReader(jsonDataString)

	request, error := http.NewRequest(http.MethodPut, url, jsonDataStringReader)

	if error != nil {
		fmt.Println("Error creating PUT request:", error)
		return
	}

	request.Header.Set("Content-Type", "application/json")

	// Making a PUT request
	client := http.Client{}
	resp, err := client.Do(request)

	if err != nil {
		fmt.Println("Error making PUT request:", err)
		return
	}

	defer resp.Body.Close()
	fmt.Println("Response Status Code:", resp.StatusCode)
	if resp.StatusCode != http.StatusOK {
		fmt.Println("Error: Received non-200 response status code")
		return
	}
	data, _ = ioutil.ReadAll(resp.Body)
	fmt.Println("Response Body:", string(data))

}

func performDeleteRequest() {
	url := "https://jsonplaceholder.typicode.com/todos/6"

	request, error := http.NewRequest(http.MethodDelete, url, nil)

	if error != nil {
		fmt.Println("Error creating DELETE request:", error)
		return
	}

	client := http.Client{}
	resp, err := client.Do(request)

	if err != nil {
		fmt.Println("Error making DELETE request:", err)
		return
	}

	defer resp.Body.Close()
	fmt.Println("Response Status Code:", resp.StatusCode)
	if resp.StatusCode != http.StatusOK {
		fmt.Println("Error: Received non-200 response status code")
		return
	}
	fmt.Println("Todo deleted successfully")
}

func main() {
	fmt.Println("We are learning CRUD operations in GoLang")
	// performGetRequest()
	// performPostRequest()
	// performUpdateRequest()
	performDeleteRequest()

}
