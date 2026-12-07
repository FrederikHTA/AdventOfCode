package main

import (
	_ "embed"
	util "frederikhta/adventofcode/util"

	set "github.com/s0rg/set"
)

//go:embed data.txt
var input string

func part1(input string) (int, error) {
	grid := util.FromString(input)
	posSet := makeTreePosSet(grid)
	squareCount := 0

	for p1 := range posSet.Iter {
		for p2 := range posSet.Iter {
			if p1.X != p2.X || !before(p1, p2) {
				continue
			}

			dx := p2.X - p1.X
			dy := p2.Y - p1.Y
			px, py := dy, -dx
			d := util.Pos{X: p1.X + px, Y: p1.Y + py}
			c := util.Pos{X: p2.X + px, Y: p2.Y + py}

			if posSet.Has(c) && posSet.Has(d) {
				squareCount++
			}
		}
	}
	return squareCount, nil
}

func part2(input string) (int, error) {
	grid := util.FromString(input)
	posSet := makeTreePosSet(grid)
	squareCount := 0

	for p1 := range posSet.Iter {
		for p2 := range posSet.Iter {
			if !before(p1, p2) {
				continue
			}

			dx := p2.X - p1.X
			dy := p2.Y - p1.Y
			for _, direction := range []int{1, -1} {
				px, py := direction*dy, -direction*dx
				d := util.Pos{X: p1.X + px, Y: p1.Y + py}
				c := util.Pos{X: p2.X + px, Y: p2.Y + py}
				if before(p1, c) && before(p1, d) && before(p2, d) && posSet.Has(c) && posSet.Has(d) {
					squareCount++
				}
			}
		}
	}
	return squareCount, nil
}

func before(a, b util.Pos) bool {
	return a.X < b.X || (a.X == b.X && a.Y < b.Y)
}

func makeTreePosSet(grid [][]string) set.Set[util.Pos] {
	posSet := set.NewOrdered[util.Pos]()
	for x := range grid {
		for y, currentChar := range grid[x] {
			if currentChar == "." {
				continue
			}

			posSet.Add(util.Pos{X: x, Y: y})
		}
	}
	return posSet
}
