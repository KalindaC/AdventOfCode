package main

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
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

func (d DayTwo) howManyMaxSteps(input []rune) (stepTotal int) {
	//var GUIDE = [6]rune{'r','o','y','g','b','v'}
	MAP_GUIDE := map[rune]int{
		'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5,
	}
	position := input[0]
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

func (d DayTwo) getMaxStepsFromInstructions(input []rune) (stepTotal int, err error) {
	if len(input) == 0 {
		return 0, errors.New("input slice cannot be empty")
	}

	colors := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	n := len(colors)

	// Anchor at 'o' (index 1)
	anchorIdx := 0
	startingRune := input[0]
	for i := 0; i < len(colors); i++ {
		if startingRune == colors[i] {
			anchorIdx = i
		}
	}
	// Build the backward circular order: ['o', 'r', 'v', 'b', 'g', 'y']
	backwardList := make([]rune, 0, n)
	for step := 0; step < n; step++ {
		idx := (anchorIdx - step + n) % n
		backwardList = append(backwardList, colors[idx])
	}

	// Sort input using each rune's index position inside backwardList
	slices.SortFunc(input, func(a, b rune) int {
		return cmp.Compare(slices.Index(backwardList, a), slices.Index(backwardList, b))
	})

	fmt.Printf("%c\n", input) // Prints characters instead of numbers

	sum := d.howManyMaxSteps(input)
	return sum, nil
}
