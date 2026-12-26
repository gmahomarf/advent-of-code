package main

import (
	"advent-of-code/2026/util/input"
	"fmt"
)

func main() {
	p1()
	p2()
}

func p1() {
	sum := 0
	for line := range input.InputLinesBytes() {
		sum += barcodeLength(line)
	}
	fmt.Println(sum)
}

func p2() {
	fmt.Println(barcodeLength(input.InputAsSingleLineBytes("2")))
}

func barcodeLength(line []byte) int {
	colorMap := make(map[byte][]int)
	pattern := make([]byte, len(line))
	for i, c := range line {
		if c == '?' {
			continue
		}
		if _, ok := colorMap[c]; !ok {
			colorMap[c] = make([]int, 0)
		}
		colorMap[c] = append(colorMap[c], i)
	}

	count := len(colorMap)
	if count < 2 {
		return 1
	}

outer:
	for ; ; count++ {
		for color, poss := range colorMap {
			for _, pos := range poss {
				if pattern[pos%count] != 0 && pattern[pos%count] != byte(color) {
					clear(pattern)
					continue outer
				}
				pattern[pos%count] = byte(color)
			}
		}
		return count
	}
}
