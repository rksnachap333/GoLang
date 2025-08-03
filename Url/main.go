package main

import (
	"fmt"
	"net/url"
)

func main() {
	fmt.Println("Learning url package in GoLang")

	urlString := "https://www.example.com/path?query=123#fragment"

	fmt.Printf("Original URL Type: %T\n", urlString)
	parsedUrl, error := url.Parse(urlString)
	if error != nil {
		fmt.Println("Error parsing URL:", error)
		return
	}

	fmt.Printf("Parsed URL: %T\n", parsedUrl)

	fmt.Println("Scheme:", parsedUrl.Scheme)
	fmt.Println("Host:", parsedUrl.Host)
	fmt.Println("Path:", parsedUrl.Path)
	fmt.Println("Query:", parsedUrl.Query())

	parsedUrl.Path = "/newpath"
	parsedUrl.RawQuery = "newquery=456"
	fmt.Println("Updated URL:", parsedUrl.String())
}

