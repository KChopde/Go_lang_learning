package main

import (
	//"fmt"
	"strconv"
)

func calculate(value1 string, value2 string) float64 {

	v1, err1 := strconv.ParseFloat(value1, 64)
	if err1 != nil {
		return 0
	}
	v2, err2 := strconv.ParseFloat(value2, 64)
	if err2 != nil {
		return 0
	}
	result := v1 + v2
	//fmt.Printf("sum is:",result)

	return result
}
