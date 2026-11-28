package part1

import (
	"fmt"
	"strconv"

	"github.com/RedStylzZ/AdventOfCode/2025/internal/helpers"
)

const CORRECT_TEST_SOLUTION = 3
const START = 50
const MIN = 0
const MAX = 99

type Direction int

func (d Direction) String() string {
	switch d {
	case Left:
		return "L"
	case Right:
		return "R"
	default:
		return ""
	}
}

const Left Direction = -1
const Right Direction = 1

type Rotation struct {
	Direction Direction
	Amount    int
}

func (r Rotation) String() string {
	return fmt.Sprintf("%s%d", r.Direction, r.Amount)
}

func LineToRotation(line string) (Rotation, error) {
	if len(line) < 2 {
		return Rotation{}, fmt.Errorf("line length < 2")
	}

	dirStr := line[0]
	var direction Direction
	switch dirStr {
	case 'L':
		direction = Left
	case 'R':
		direction = Right
	default:
		return Rotation{}, fmt.Errorf("invalid direction: %q", rune(dirStr))
	}

	amount, err := strconv.Atoi(line[1:])
	if err != nil {
		return Rotation{}, err
	}

	return Rotation{Direction: direction, Amount: amount}, nil
}

func ReadAndMap(filename string) ([]Rotation, error) {
	lines, err := helpers.ReadAndSplitFile(filename)
	if err != nil {
		return nil, err
	}

	rotations := make([]Rotation, len(lines))
	for i := range lines {
		rotations[i], err = LineToRotation(lines[i])
		if err != nil {
			return nil, fmt.Errorf("line %d: %s", i, err)
		}
	}

	return rotations, nil
}

func partOne(filename string) (int, error) {
	rotations, err := ReadAndMap(filename)
	if err != nil {
		return 0, err
	}

	var solution int
	currentPos := START
	for _, rot := range rotations {
		currentPos = (currentPos + (rot.Amount * int(rot.Direction))) % 100
		if 0 == currentPos {
			solution++
		}
	}

	return solution, nil
}

const TEST_FILENAME = "day1/input/p1p1_test.txt"
const PUZZLE1_PART1_FILENAME = "day1/input/p1p1.txt"

func PartOne() error {
	testSolution, err := partOne(TEST_FILENAME)
	if err != nil {
		return fmt.Errorf("test: %s", err)
	}
	if testSolution != CORRECT_TEST_SOLUTION {
		return fmt.Errorf("invalid test solution, got %d should be %d", testSolution, CORRECT_TEST_SOLUTION)
	}

	p1p1Solution, err := partOne(PUZZLE1_PART1_FILENAME)
	if err != nil {
		return fmt.Errorf("p1p1: %s", err)
	}
	fmt.Printf("Puzzle 1 Part 1: %d\n", p1p1Solution)

	return nil
}
