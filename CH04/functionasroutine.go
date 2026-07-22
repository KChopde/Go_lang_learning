package main

import (
	"fmt"
	"time"
)

func main() {
	go say("Hello from the Go routine")
	fmt.Println("Hello from the main function")

	go func(message string) {
		fmt.Println(message)
	}("Hello from the anonymous function")

	time.Sleep(2 * time.Second)
	fmt.Println("All done!")
}

func say(message string) {
	time.Sleep(1 * time.Second)
	fmt.Println(message)
}
