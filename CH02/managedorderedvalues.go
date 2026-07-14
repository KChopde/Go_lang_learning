package main

import (
	"fmt"
)

func main() {
	//this is a slice
	//var colors = []string{"Red", "Green", "Blue"}
	var colors = make([]string, 0, 3)
	colors = append(colors, "Red")
	colors = append(colors, "Green")
	colors = append(colors, "Blue")
	fmt.Println("Colors:", colors)
	fmt.Println("Number of colors:", len(colors))

	colors = append(colors, "Purple", "Fuschia")
	fmt.Println("Colors:", colors)

	colors = remove(colors, 0)
	fmt.Println(colors)

}

func remove(slice []string, i int) []string {
	return append(slice[:i], slice[i+1:]...)
}
