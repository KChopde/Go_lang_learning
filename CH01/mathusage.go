package main

import (
	"fmt"
	"math"
)

func main() {
	f1, f2, f3 := 23.5, 65.1, 76.3
	floatSum := f1 + f2 + f3
	fmt.Println("Float sum", floatSum)

	sum := math.Round(floatSum*100) / 100
	fmt.Printf("Rounded value of sum is now %v\n\n", sum)

	fmt.Printf("The value of PI is %v\n", math.Pi)

	circleRadius := 15.5
	circumference := 2 * math.Pi * circleRadius
	fmt.Printf("Circumference: %.2f\n", circumference)
}
