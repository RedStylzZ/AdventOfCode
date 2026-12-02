package main

import (
	"log"
	"os"
	"strings"
)

type Color = rune

const (
	RED    Color = 'r'
	ORANGE Color = 'o'
	YELLOW Color = 'y'
	GREEN  Color = 'g'
	BLUE   Color = 'b'
	VIOLET Color = 'v'
)

const START_COLOR = RED
const PATTERN = "roygbv"

func findNextColorIdx(currentIdx int, color Color) int {
	i := currentIdx
	for {
		i++
		if i >= len(PATTERN) {
			i = 0
		}
		if rune(PATTERN[i]) == color {
			return i
		}
	}
}

func calculateDistance(current, next, maxLength int) int {
	var result int
	if next >= current {
		result = next - current
	} else {
		result = (maxLength - current) + next
	}

	if result == 0 {
		return maxLength
	}
	return result
}

func calculateProgramTravelDistance(program string) int {
	currentIdx := 0
	distance := 0
	for _, color := range program {
		newIdx := findNextColorIdx(currentIdx, color)
		if newIdx == -1 {
			log.Fatalf("color %q not found", color)
		}

		calculated := calculateDistance(currentIdx, newIdx, len(PATTERN))
		distance += calculated
		currentIdx = newIdx
	}

	return distance
}

func runPartOne(filename string) (int, error) {
	program, err := os.ReadFile(filename)
	if err != nil {
		return 0, err
	}

	distance := calculateProgramTravelDistance(string(program))

	return distance, nil
}

func getNextFartherstColor(colorMap map[Color]int, currentColor Color) Color {
	idx := strings.Index(PATTERN, string(currentColor)) - 1
	for {
		if idx < 0 {
			idx = len(PATTERN) - 1
		}
		color := Color(PATTERN[idx])
		count, ok := colorMap[color]
		if ok && count != 0 {
			return color
		}
		idx--
	}
}

func rearrangeProgram(program string) string {
	colorCountMap := make(map[Color]int)
	for _, color := range program {
		colorCountMap[color]++
	}

	newProgram := make([]Color, 0, len(program))
	currentColor := START_COLOR
	for {
		for range colorCountMap[Color(currentColor)] {
			newProgram = append(newProgram, currentColor)
		}
		delete(colorCountMap, currentColor)

		if len(colorCountMap) == 0 {
			break
		}

		currentColor = getNextFartherstColor(colorCountMap, currentColor)
	}
	return string(newProgram)
}

func runPartTwo(filename string) (int, error) {
	program, err := os.ReadFile(filename)
	if err != nil {
		return 0, err
	}

	distance := calculateProgramTravelDistance(rearrangeProgram(string(program)))

	return distance, nil
}

func main() {
	sum, err := runPartOne("input/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Day 2 Part 1: %d", sum)

	sum, err = runPartTwo("input/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Day 2 Part 2: %d", sum)
}
