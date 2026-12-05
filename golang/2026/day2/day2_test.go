package main

import (
	testutil "frederikhta/adventofcode/testutil"
	"testing"
)

func TestOne(t *testing.T) {
	testutil.RunPartCases(t, part1, []testutil.PartCase{
		{Name: "example", Give: testInput, Want: 186276},
		// {Name: "puzzle input", Give: input, Want: 0},
	})
}

// func TestTwo(t *testing.T) {
// 	testutil.RunPartCases(t, part2, []testutil.PartCase{
// 		{Name: "example", Give: testInput, Want: 0},
// 		{Name: "puzzle input", Give: input, Want: 0},
// 	})
// }
