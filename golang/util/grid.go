package util

import (
	"strings"
)

func FromString(input string) [][]string {
	lines := strings.Split(strings.TrimSpace(input), "\r\n")
	grid := make([][]string, len(lines))

	for x, rows := range lines {
		if rows == "" {
			continue
		}

		data := strings.Split(strings.TrimSpace(rows), "")
		grid[x] = data
	}

	return grid
}
