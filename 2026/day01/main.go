package main

import (
	"fmt"
	"slices"
	"strconv"

	"advent-of-code/2026/util"
)

func main() {
	solve()
}

func solve() {
	ids := make(map[int]int)

	for line := range util.ReadInputLineByLine() {
		if line != "" {
			id, _ := strconv.Atoi(line)
			ids[id]++
		}
	}

	entries := make([][2]int, 0, len(ids))

	for k, v := range ids {
		entries = append(entries, [2]int{k, v})
	}

	slices.SortFunc(entries, func(a [2]int, b [2]int) int { return b[1] - a[1] })

	// Part 1
	fmt.Println(entries[0][0] * entries[1][0] * entries[2][0])

	// Part 2
	l := len(entries)
	fmt.Println(entries[l-1][0] * entries[l-2][0] * entries[l-3][0])
}
