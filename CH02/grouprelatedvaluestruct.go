package main

import (
	"fmt"
)

func main() {
	poodle := Dog{Breed: "Poodle", Weight: 20}
	fmt.Println(poodle)
	fmt.Printf("%+v\n", poodle)
	fmt.Printf("Breed: %v, Weight: %v", poodle.Breed, poodle.Weight)
}

type Dog struct {
	Breed  string
	Weight int
}
