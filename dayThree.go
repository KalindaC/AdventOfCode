package main

import (
	"bufio"
	"fmt"
	"os"
)

type DayThree struct {
}

func (d DayThree) mapForest(fileName string) (grid [][]rune, err error) {
	file, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	grid = make([][]rune, 0)

	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, []rune(line))

	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return grid, err

}

func (d DayThree) viewGrid(grid [][]rune) { //O(N)^2
	for i := range grid {
		//fmt.Print("Line ", i, ": ", len(grid[i]), " items \n")
		for j := range grid[i] {
			fmt.Print(string(grid[i][j]), ", ")
		}
		fmt.Println("")
	}
}
