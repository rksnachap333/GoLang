package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Hello, World! Time package example")

	currentTime := time.Now()
	fmt.Println("Current time:", currentTime)

	formattedTime := currentTime.Format("02-01-2006, Monday, 15:04:05")
	fmt.Println("Formatted time:", formattedTime)
	formattedTime = currentTime.Format("2006/01/02 03:04 PM")
	fmt.Println("Formatted time with different layout:", formattedTime)

	strLayout := "2006-01-02"
	dateStr := "2025-08-02"
	parsedTime, _ := time.Parse(strLayout, dateStr)

	fmt.Println("Parsed time from string:", parsedTime)
	fmt.Println("Year:", parsedTime.Year())
	fmt.Println("Month:", parsedTime.Month())
}
