package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	numbers, err := readInputToList("input_day1.txt")
	if err != nil {
		panic(err)
	}
	top, err := getTop3(numbers)
	for i := range top {
		fmt.Print(i, ", ")
	}
}

func getTop3(numberList []int) (top3 []int, err error) {
	counted := getIdCounts(numberList)
	ids := make([]int, 0, len(counted))
	top := make([]int, 0, 3)
	for id := range counted {
		ids = append(ids, id)
	}

	sort.Slice(ids, func(i, j int) bool {
		return counted[ids[i]] > counted[ids[j]]
	})
	fmt.Print(ids)

	for i := 0; i < 3 && i < len(ids); i++ {
		top = append(top, ids[i])
	}

	return top, err
}

func getIdCounts(numberList []int) (counted map[int]int) {
	myMap := make(map[int]int)

	for i := 0; i < len(numberList); i++ {
		value, exists := myMap[numberList[i]]

		if exists {
			myMap[numberList[i]] = value + 1
			//fmt.Println(value)
		} else {
			myMap[numberList[i]] = 1
		}
	}

	return myMap

}

func readInputToList(fileName string) (numberList []int, err error) {
	file, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var numbers []int

	for scanner.Scan() {
		line := scanner.Text()

		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}

		numbers = append(numbers, num)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return numbers, err
}
