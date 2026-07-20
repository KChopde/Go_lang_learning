package main

import (
	"fmt"
)

func main() {
	//colors := []string{"red", "green", "blue", "yellow", "orange"}
	// for i := 0; i < len(colors); i++ {
	// 	println(colors[i])
	// }

	// for i := range colors {
	// 	println(colors[i])
	// }

	// for _, color := range colors {
	// 	println(color)
	// }

	// states := make(map[string]string)
	// states["NY"] = "New York"
	// states["CA"] = "California"
	// states["TX"] = "Texas"
	// for state, _ := range states {
	// 	println(states[state])
	// }

	value := 0
	sum := 0
	for value < 5 {
		sum += value
		fmt.Printf("Value: %v\n", value)
		fmt.Printf("Sum: %v\n", sum)
		value++
	}

	sum = 1
	for sum < 1000 {
		sum += sum
		if sum > 200 {
			goto theEnd
		}
	}
theEnd:
	println("end of program")
	fmt.Printf("Sum: %v\n", sum)
}
