package main

import (
	"bufio"
	"os"
	"sort"
	"strconv"
)

type DayOne struct {
}

func getTop3(numberList []int) (top3 []int, err error) {
	counted := getIdCounts(numberList)
	top := make([]int, 0, 3)

	ids := sortIds(counted)

	for i := 0; i < 3 && i < len(ids); i++ {
		top = append(top, ids[i])
	}

	return top, err
}
func getBottom3(numberList []int) (bottom3 []int, err error) {
	counted := getIdCounts(numberList)
	bottom := make([]int, 0, 3)

	ids := sortIds(counted)

	for i := len(ids) - 1; i >= len(ids)-3; i-- {
		bottom = append(bottom, ids[i])
	}

	return bottom, err
}
func sortIds(mapCounted map[int]int) (sortedIds []int) {
	ids := make([]int, 0, len(mapCounted))
	//
	for id := range mapCounted {
		ids = append(ids, id)
	}

	sort.Slice(ids, func(i, j int) bool {
		return mapCounted[ids[i]] > mapCounted[ids[j]]
	})
	return ids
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
