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

func PartOne(filename string) (int, error) {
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
		return counters[i].Count > counters[j].Count
	})

	for _, count := range counters[:3] {
		fmt.Printf("%d:%d\n", count.ID, count.Count)
	}
	return counters[0].ID * counters[1].ID * counters[2].ID, nil
}

const TEST_SOLUTION = 186276

func main() {
	sum, err := PartOne("input/test.txt")
	if err != nil {
		log.Fatal(err)
	}
	if sum != TEST_SOLUTION {
		log.Fatalf("test failed. got %d wanted %d", sum, TEST_SOLUTION)
	}
	log.Println("Test Success")

	sum, err = PartOne("input/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Day 1 Part 1: %d", sum)
}
