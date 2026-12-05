package main

import (
	_ "embed"
	"strings"
)

//go:embed data.txt
var input string

//go:embed testdata.txt
var testInput string

var distanceMap = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func part1(input string) (int, error) {
	split := strings.Split(strings.TrimSpace(input), "")
	totalDistance := 0
	currentPos := distanceMap["r"]
	for _, i := range split {
		newPos := distanceMap[i]
		dist := calculateDistance(currentPos, newPos)
		totalDistance += dist
		currentPos = newPos
	}

	return totalDistance, nil
}

func part2(input string) (int, error) {
	split := strings.Split(strings.TrimSpace(input), "")
	currentPos := distanceMap["r"]

	totalDistance := 0
	colorCounts := map[string]int{}
	for _, i := range split {
		colorCounts[i]++
	}

	for i := range strings.SplitSeq("rvbgyo", "") {
		entryCount := colorCounts[i]
		if entryCount == 0 {
			continue
		}

		newPos := distanceMap[i]
		dist := calculateDistance(currentPos, newPos)
		totalDistance += dist + ((entryCount - 1) * 6)
		currentPos = newPos
	}

	return totalDistance, nil
}

func calculateDistance(currentPos, newPos int) int {
	dist := (newPos - currentPos) % 6
	if dist <= 0 {
		dist = dist + 6
	}

	return dist
}
