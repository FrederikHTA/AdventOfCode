package main

import (
	_ "embed"
	"fmt"
)

//go:embed data.txt
var input string

//go:embed testdata.txt
var testInput string

func part1(input string) (int, error) {
	fmt.Println(input)
	return 0, nil
}

func part2(input string) (int, error) {
	fmt.Println(input)
	return 0, nil
}
