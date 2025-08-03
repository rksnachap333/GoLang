package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Print("Hello, World! This is data conversion in GoLang\n")

	var num int = 40
	var floatNum float64 = float64(num)

	var str string = strconv.Itoa(num)

	fmt.Println("Integer value:", num)
	fmt.Println("Converted float value:", floatNum)
	fmt.Println("Type of num:", fmt.Sprintf("%T", num))
	fmt.Println("Type of floatNum:", fmt.Sprintf("%T", floatNum))
	fmt.Println("Converted string value:", str)
	fmt.Println("Type of str:", fmt.Sprintf("%T", str))

	number := "12345"
	number_int, _ := strconv.Atoi(number)

	fmt.Println("Converted string to int:", number_int)
	fmt.Println("Type of number_int:", fmt.Sprintf("%T", number_int))

}
