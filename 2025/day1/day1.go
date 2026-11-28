package day1

import (
	"github.com/RedStylzZ/AdventOfCode/2025/day1/part1"
	"github.com/RedStylzZ/AdventOfCode/2025/day1/part2"
)

func PuzzleOne() error {
	err := part1.PartOne()
	if err != nil {
		return err
	}
	err = part2.PartTwo()
	if err != nil {
		return err
	}

	return nil
}
