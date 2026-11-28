package main

import (
	"log"

	"github.com/RedStylzZ/AdventOfCode/2025/day1"
)

func main() {
	err := day1.PuzzleOne()
	if err != nil {
		log.Fatalf("day 1 puzzle 1: %s", err)
	}
}
