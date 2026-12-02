package main

import (
	"log"
	"os"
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

const PATTERN = "roygbv"
const START_COLOR = RED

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

func run(filename string) (int, error) {
	program, err := os.ReadFile(filename)
	if err != nil {
		return 0, err
	}

	distance := calculateProgramTravelDistance(string(program))

	return distance, nil
}

func main() {
	sum, err := run("input/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Day 2 Part 1: %d", sum)
}
