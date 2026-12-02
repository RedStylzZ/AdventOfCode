package main

import (
	"fmt"
	"log"
	"sort"
	"strconv"

	"github.com/RedStylzZ/AdventOfCode/internal/helpers"
)

type Counter struct {
	ID    int
	Count int
}

func calculateIDs(filename string, reverse bool) (int, error) {
	lines, err := helpers.ReadAndSplitFile(filename)
	if err != nil {
		return 0, err
	}

	numCounter := make(map[int]*Counter)
	for i, line := range lines {
		id, err := strconv.Atoi(line)
		if err != nil {
			return 0, fmt.Errorf("line %d: %w", i, err)
		}

		_, ok := numCounter[id]
		if !ok {
			numCounter[id] = &Counter{ID: id, Count: 1}
		} else {
			numCounter[id].Count++
		}
	}

	counters := make([]*Counter, 0, len(numCounter))
	for _, counter := range numCounter {
		counters = append(counters, counter)
	}
	sort.Slice(counters, func(i, j int) bool {
		result := counters[i].Count > counters[j].Count
		if reverse {
			return !result
		}
		return result
	})

	return counters[0].ID * counters[1].ID * counters[2].ID, nil
}

const PART_1_TEST_SOLUTION = 186276
const PART_2_TEST_SOLUTION = 193050

func main() {
	sum, err := calculateIDs("input/test.txt", false)
	if err != nil {
		log.Fatal(err)
	}
	if sum != PART_1_TEST_SOLUTION {
		log.Fatalf("test part 1 failed. got %d wanted %d", sum, PART_1_TEST_SOLUTION)
	}
	log.Println("Test Success")

	sum, err = calculateIDs("input/input.txt", false)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Day 1 Part 1: %d", sum)

	sum, err = calculateIDs("input/test.txt", true)
	if err != nil {
		log.Fatal(err)
	}
	if sum != PART_2_TEST_SOLUTION {
		log.Fatalf("test part 2 failed. got %d wanted %d", sum, PART_2_TEST_SOLUTION)
	}
	log.Println("Test Success")

	sum, err = calculateIDs("input/input.txt", true)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Day 1 Part 2: %d", sum)
}
