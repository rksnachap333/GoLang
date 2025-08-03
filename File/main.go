package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Working with GoLang files!")

	// file, error := os.Create("example.txt")
	// if error != nil {
	// 	fmt.Println("Error opening file:", error)
	// 	return
	// }

	// defer file.Close()

	// fmt.Println("File created successfully:", file.Name())

	// contet := "Hello word from GoLang! to example.txt abcd"

	// byte, err := io.WriteString(file, contet+"\n")
	// if err != nil {
	// 	fmt.Println("Error writing to file:", err)
	// 	return
	// }

	// fmt.Printf("Wrote %d bytes to file.\n", byte)

	file, error := os.Open("example.txt")

	if error != nil {
		fmt.Println("Error opening file:", error)
		return
	}

	defer file.Close()

	// create a buffer to hold the file content
	buffer := make([]byte, 1024)
	for {
		n, error := file.Read(buffer)
		if error == io.EOF {
			fmt.Println("End of file reached.")
			break
		}

		//process the read bytes
		fmt.Printf("Read %d bytes: %s\n", n, buffer[:n])

	}

}
