package main

import (
	"bufio"
	"fmt"
	"os"
	"unicode"
	"unicode/utf8"
)

type DayTwo struct {
}

func (d DayTwo) readInputToCharList(fileName string) (runeSlice []rune, err error) {
	file, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanRunes)

	var runes []rune
	for scanner.Scan() {
		r, _ := utf8.DecodeRune(scanner.Bytes())

		// Skip invalid UTF-8 bytes
		if r == utf8.RuneError {
			continue
		}
		// Normalize Windows \r\n to \n by dropping \r
		if r == '\r' {
			continue
		}
		// Skip non-printable control chars (except newline and tab)
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			continue
		}
		if r == utf8.RuneError || unicode.IsSpace(r) || unicode.IsControl(r) {
			continue
		}

		runes = append(runes, r)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return runes, err
}

func (d DayTwo) howManySteps(input []rune) (stepTotal int) {
	//var GUIDE = [6]rune{'r','o','y','g','b','v'}
	MAP_GUIDE := map[rune]int{
		'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5,
	}
	position := 'r'
	totalSteps := 0

	for i := 0; i < len(input); i++ {
		nextPosition := input[i]
		steps := ((MAP_GUIDE[nextPosition] - MAP_GUIDE[position]) + len(MAP_GUIDE)) % len(MAP_GUIDE)
		if steps == 0 {
			steps = len(MAP_GUIDE)
		}
		totalSteps = totalSteps + steps
		fmt.Println("Step", i+1, ": Steps: ", steps, " TotalSteps: ", totalSteps, " Next Position", nextPosition)
		position = nextPosition
	}
	return totalSteps
}

func (d DayTwo) rearrangeStepsforMax(input []rune) (stepTotal int) {
	MAP_GUIDE := map[rune]int{
		'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5,
	}
	position := 'r'
	totalSteps := 0
	for i := 0; i < len(input); i++ {
		nextPosition := input[i]
		steps := (MAP_GUIDE[position] + len(MAP_GUIDE)) % len(MAP_GUIDE)
		if steps == 0 {
			steps = len(MAP_GUIDE)
		}
		totalSteps = totalSteps + steps
		fmt.Println("Step", i+1, ": Steps: ", steps, " TotalSteps: ", totalSteps, " Next Position", nextPosition)
		position = nextPosition
	}

}
