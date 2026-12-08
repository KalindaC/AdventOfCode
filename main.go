package main

import (
	"fmt"
)

func main() {
	day2 := DayTwo{}
	numbers, err := day2.readInputToCharList("input_day2.txt")
	if err != nil {
		panic(err)
	}

	totalSteps := day2.howManySteps(numbers)

	fmt.Print("Total: ", totalSteps)
}
