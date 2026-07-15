package main

import (
	"fmt"
	"sort"
)

func main() {

	states := make(map[string]string)
	states["NY"] = "New York"
	states["NJ"] = "New Jersey"
	states["CT"] = "Connecticut"
	fmt.Println(states)

	california := "CA"
	states[california] = "California"
	fmt.Println(states)

	delete(states, "NJ")
	fmt.Println(states)

	states["MI"] = "Michigan"
	fmt.Println(states)

	for k, v := range states {
		fmt.Printf("%v: %v\n", k, v)
	}

	keys := make([]string, len(states))
	i := 0
	for k := range states {
		keys[i] = k
		i++
	}
	sort.Strings(keys)
	fmt.Println("Sorted keys:")

	for i := range keys {
		fmt.Println(states[keys[i]])
	}

}
