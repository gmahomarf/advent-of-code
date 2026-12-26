package main

import (
	"bytes"
	"fmt"

	"advent-of-code/2026/util/input"
)

func main() {
	p1()
	p2()
}

func p1() {
	input := input.ReadInput("3")

	grid := make([][]byte, 0, 20)

	for line := range bytes.Lines(input) {
		grid = append(grid, line)
	}

	c := 0
	size := len(grid)

	for y := 0; y < size-1; y++ {
		for x := 0; x < size-1; x++ {
			maxSize := min(size-y-1, size-x-1)
			if grid[y][x] != '#' {
				continue
			}
			for dx := 1; dx <= maxSize; dx++ {
				c += isSquare(grid[:], x, y, dx, 0)
			}
		}
	}

	fmt.Println(c)
}

func p2() {
	input := input.ReadInput("7")

	grid := make([][]byte, 0, 20)

	for line := range bytes.Lines(input) {
		grid = append(grid, line)
	}

	c := 0
	size := len(grid)

	for y := 0; y < size-1; y++ {
		for x := 0; x < size-1; x++ {
			maxDX := min(size-y-1, size-x-1)
			if grid[y][x] != '#' {
				continue
			}
			for dx := 1; dx <= maxDX; dx++ {
				for dy := 0; dy+dx <= size; dy++ {
					c += isSquare(grid[:], x, y, dx, dy)
				}
			}
		}
	}

	fmt.Println(c)
}

func isSquare(grid [][]byte, x, y, dx, dy int) int {
	max := len(grid)

	if x-dy < 0 || y+dy+dx >= max {
		return 0
	}
	if grid[y+dy][x+dx] == '#' && grid[y+dy+dx][x+dx-dy] == '#' && grid[y+dx][x-dy] == '#' {
		return 1
	}
	return 0
}
