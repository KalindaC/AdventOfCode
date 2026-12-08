package main

import (
	"fmt"
)

func main() {
	numbers, err := readInputToList("input_day1.txt")
	if err != nil {
		panic(err)
	}
	top, err := getBottom3(numbers)
	for i := range top {
		fmt.Print(top[i], ", ")
	}
	sum := top[0] * top[1] * top[2]
	fmt.Print("Sum:", sum)
}
