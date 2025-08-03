package main

import (
	"fmt"
	"time"
)

func sayHello() {

	// time.Sleep(5 * time.Second)
	fmt.Println("Hello, World!")
	fmt.Println("Say hello task completed.")
}

func sayHi() {
	fmt.Println("Hi, there!")
	fmt.Println("Say hi task completed.")
}

func main() {
	fmt.Println("-----------------Go Routines Example------------------")
	go sayHello()
	go sayHi()

	time.Sleep(900 * time.Millisecond) // Wait for goroutine to finish
	fmt.Println("Main function finished execution.")
}
