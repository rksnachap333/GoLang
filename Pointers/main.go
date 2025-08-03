package main

import "fmt"

func main() {
	fmt.Println("Hello, World! Dont fear this is pointers in GoLang")

	var a int = 10

	var ptr *int = &a

	fmt.Println("Value of a:", a)
	fmt.Println("Address of a:", &a)
	fmt.Println("Value of ptr:", ptr)
	fmt.Println("Value pointed to by ptr:", *ptr)
}
