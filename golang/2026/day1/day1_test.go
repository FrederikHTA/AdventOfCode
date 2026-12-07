package main

import (
	_ "embed"
	testutil "frederikhta/adventofcode/testutil"
	"testing"
)

//go:embed testdata.txt
var testInput string

func TestOne(t *testing.T) {
	testutil.RunPartCases(t, part1, []testutil.PartCase{
		{Name: "example", Give: testInput, Want: 186276},
		{Name: "puzzle input", Give: input, Want: 122120325},
	})
}

func TestTwo(t *testing.T) {
	testutil.RunPartCases(t, part2, []testutil.PartCase{
		{Name: "example", Give: testInput, Want: 193050},
		{Name: "puzzle input", Give: input, Want: 134809948},
	})
}
