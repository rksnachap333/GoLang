package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Hello, World!")
	fmt.Print("Enter your name :")
	// var name string

	// fmt.Scan(&name)
	// fmt.Printf("Hello, %s!\n", name)
	reader := bufio.NewReader(os.Stdin)
	description, _ := reader.ReadString('\n')
	fmt.Printf("You entered: %s", description)
}
