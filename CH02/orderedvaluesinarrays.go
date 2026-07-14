package main

import (
	"fmt"
)

func main() {
	var colors [3]string
	colors[0] = "Red"
	colors[1] = "Green"
	colors[2] = "Blue"
	fmt.Println("Arrays:", colors)

	var numbers = [5]int{5, 3, 1, 3, 4}
	fmt.Println("Numbers:", numbers)
	fmt.Println("Number of colors:", len(colors))
	fmt.Println("Number of numbers:", len(numbers))
}
