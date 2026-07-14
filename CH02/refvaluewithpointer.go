package main

import (
	"fmt"
)

func main() {

	anInt := 42
	var p *int = &anInt
	if p == nil {
		fmt.Println("p is nil")
	} else {
		fmt.Println("Value of p is", *p)
	}

	value1 := 4.13
	pointer1 := &value1
	*pointer1 = *pointer1 / 31
	fmt.Println("Value 1:", *pointer1)
	fmt.Println("Original value:", value1)
}
