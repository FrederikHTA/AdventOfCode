package main

import (
	_ "embed"
	testutil "frederikhta/adventofcode/testutil"
	"testing"
)

//go:embed testdata.txt
var testInput string

//go:embed testdata2.txt
var testInput2 string

//go:embed testdata3.txt
var testInput3 string

func TestOne(t *testing.T) {
	testutil.RunPartCases(t, part1, []testutil.PartCase{
		{Name: "example", Give: testInput, Want: 1},
		{Name: "example2", Give: testInput2, Want: 2},
		{Name: "example3", Give: testInput3, Want: 0},
		{Name: "puzzle input", Give: input, Want: 394},
	})
}

func TestTwo(t *testing.T) {
	testutil.RunPartCases(t, part2, []testutil.PartCase{
		{Name: "example", Give: testInput, Want: 1},
		{Name: "example2", Give: testInput2, Want: 2},
		{Name: "example3", Give: testInput3, Want: 1},
		{Name: "puzzle input", Give: input, Want: 1968},
	})
}
