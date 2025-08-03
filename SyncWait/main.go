package main

import (
	"fmt"
	"sync"
)

func worker(i int, wg *sync.WaitGroup) {

	defer wg.Done()
	fmt.Printf("Worker %d is starting...\n", i)
	fmt.Printf("Worker %d is doing some work...\n", i)
	fmt.Printf("Worker %d has finished work.\n", i)

}

func main() {
	fmt.Println("-----------------Sync WaitGroup Example------------------")

	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1) // Increment the WaitGroup counter
		go worker(i, &wg)
	}

	wg.Wait()

	fmt.Println("All workers have been started.")
}
