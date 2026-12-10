package main

func main() {
	day3 := DayThree{}
	grid, err := day3.mapForest("input_day3.txt")
	if grid == nil {
		panic(err)
	}

}
