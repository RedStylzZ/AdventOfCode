package part2

import (
	"fmt"
	"math"

	"github.com/RedStylzZ/AdventOfCode/2025/day1/part1"
)

const CORRECT_TEST_SOLUTION_PART2 = 6

func mod(a, b int) int {
	return (a%b + b) % b
}

func partTwo(filename string) (int, error) {
	rotations, err := part1.ReadAndMap(filename)
	if err != nil {
		return 0, err
	}

	solution := 0
	currentPos := part1.START
	for _, rot := range rotations {
		result := currentPos + (rot.Amount * int(rot.Direction))
		newPos := mod(result, 100)
		rounds := int(math.Floor(math.Abs(float64(result)) / 100.0))

		if result <= 0 && currentPos != 0 {
			rounds++
		}

		currentPos = int(newPos)
		solution += int(rounds)
	}

	return solution, nil
}

const TEST_FILENAME_PART2 = "day1/input/p1p1_test.txt"
const PART2_FILENAME = "day1/input/p1p1.txt"

func PartTwo() error {
	testSolution, err := partTwo(TEST_FILENAME_PART2)
	if err != nil {
		return fmt.Errorf("test: %s", err)
	}
	if testSolution != CORRECT_TEST_SOLUTION_PART2 {
		return fmt.Errorf("invalid test solution, got %d should be %d", testSolution, CORRECT_TEST_SOLUTION_PART2)
	}

	solution, err := partTwo(PART2_FILENAME)
	if err != nil {
		return err
	}
	fmt.Printf("Puzzle 1 Part 2: %d\n", solution)

	return nil
}
