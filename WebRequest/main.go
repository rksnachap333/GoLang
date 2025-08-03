package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	fmt.Println("Hello, World! Web request practice in GoLang")

	resp, error := http.Get("https://jsonplaceholder.typicode.com/todos/1")
	if error != nil {
		fmt.Println("Error fetching the URL:", error)
		return
	}

	defer resp.Body.Close()

	fmt.Println("Response Status Code:", resp.StatusCode)
	fmt.Printf("Response Type: %T\n", resp)

	data, error := ioutil.ReadAll(resp.Body)

	if error != nil {
		fmt.Println("Error reading the response body:", error)
		return
	}

	fmt.Println("Response Body:", string(data))
}
