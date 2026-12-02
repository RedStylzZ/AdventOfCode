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

func calculateDistance(current, next, maxLength int) int {
	if current == next {
		return maxLength
	}
	if next > current {
		return next - current
	}
	return (maxLength - current) + next
}

func calculateProgramTravelDistance(program string) int {
	currentIdx := 0
	distance := 0
	for _, color := range program {
		newIdx := strings.Index(PATTERN, string(color))
		if newIdx == -1 {
			log.Fatalf("color %q not found", color)
		}

		distance += calculateDistance(currentIdx, newIdx, len(PATTERN))
		currentIdx = newIdx
	}

	return distance
}

func getNextFartherstColor(colorMap map[Color]int, currentColor Color) Color {
	idx := strings.Index(PATTERN, string(currentColor)) - 1
	for {
		if idx < 0 {
			idx = len(PATTERN) - 1
		}
		color := Color(PATTERN[idx])
		_, ok := colorMap[color]
		if ok {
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

func main() {
	program, err := os.ReadFile("input/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	// Part 1
	sum := calculateProgramTravelDistance(string(program))
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Day 2 Part 1: %d", sum)

	// Part 2
	sum = calculateProgramTravelDistance(rearrangeProgram(string(program)))
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Day 2 Part 2: %d", sum)
}
