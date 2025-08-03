package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("Hello, World! in the Strings package")

	data := "ram,shyam,krishna,radha,sita"

	parts := strings.Split(data, ",")

	fmt.Println("Original string:", data)
	fmt.Println("Split parts:", parts)

	str := "0ne two three two two four two five"

	count := strings.Count(str, "two")
	fmt.Println("Count of 'two' in the string:", count)

	str = "        Hello, World!    "
	trimmedStr := strings.TrimSpace(str)
	fmt.Println("Trimmed string:", trimmedStr)

}
