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
		{Name: "example", Give: testInput, Want: 16},
		{Name: "example", Give: "roygbv", Want: 11},
		{Name: "example", Give: "vbgyor", Want: 30},
		{Name: "example", Give: "vvvvvv", Want: 35},
		{Name: "puzzle input", Give: input, Want: 3690},
	})
}

func TestTwo(t *testing.T) {
	testutil.RunPartCases(t, part2, []testutil.PartCase{
		{Name: "example", Give: "rybryb", Want: 32},
		{Name: "example", Give: "vrvbvg", Want: 33},
		{Name: "example", Give: "groovyyoyo", Want: 55},
		{Name: "example", Give: "testInputroygbvroygbvroygbv", Want: 103},
		{Name: "puzzle input", Give: input, Want: 6115},
	})
}
