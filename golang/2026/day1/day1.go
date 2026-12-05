package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed data.txt
var input string

//go:embed testdata.txt
var testInput string

func main() {
	result, err := part1(input)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Result of part 1: %d\n", result)
}

func part1(input string) (int, error) {
	const count = 3

	occurrences, err := countOccurrences(input)
	if err != nil {
		return 0, fmt.Errorf("build occurrences map: %w", err)
	}

	if len(occurrences) < count {
		return 0, fmt.Errorf("need at least %d distinct values, got %d", count, len(occurrences))
	}

	values := slices.Collect(maps.Keys(occurrences))
	slices.SortFunc(values, func(a, b int) int {
		if result := cmp.Compare(occurrences[b], occurrences[a]); result != 0 {
			return result
		}
		return cmp.Compare(b, a)
	})

	product := getProduct(values[:count])

	return product, nil
}

func part2(input string) (int, error) {
	const count = 3

	occurrences, err := countOccurrences(input)
	if err != nil {
		return 0, fmt.Errorf("could not build occurences map %q", err)
	}

	if len(occurrences) < count {
		return 0, fmt.Errorf("need at least %d distinct values, got %d", count, len(occurrences))
	}

	values := slices.Collect(maps.Keys(occurrences))
	slices.SortFunc(values, func(a, b int) int {
		if result := cmp.Compare(occurrences[a], occurrences[b]); result != 0 {
			return result
		}
		return cmp.Compare(a, b)
	})

	product := getProduct(values[:count])

	return product, nil
}

func getProduct(values []int) int {
	product := 1
	for _, value := range values {
		product *= value
	}
	return product
}

func countOccurrences(input string) (map[int]int, error) {
	occurrences := make(map[int]int)

	for index, field := range strings.Fields(input) {
		value, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("parse input item %d: %w", index+1, err)
		}

		occurrences[value]++
	}
	return occurrences, nil
}
