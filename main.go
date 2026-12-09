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

	totalSteps, err := day2.getMaxStepsFromInstructions(numbers)

	fmt.Print("Total: ", totalSteps)
}
