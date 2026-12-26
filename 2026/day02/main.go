package main

import (
	"fmt"
	"slices"

	"advent-of-code/2026/util/input"
)

var roygbv = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	p1()
	p2()
}

func p1() {
	input := input.ReadExampleInput()

	fmt.Println(getDistance(input))

}

func p2() {
	input := input.ReadInput()

	slices.SortFunc(input, func(a byte, b byte) int {
		if a == 'r' {
			return -1
		} else if b == 'r' {
			return 1
		} else {
			return roygbv[b] - roygbv[a]
		}
	})

	fmt.Println(getDistance(input))
}

func getDistance(input []byte) int {
	p := 0
	d := 0
	for _, m := range input {
		next, ok := roygbv[m]
		if ok {
			c := next - p
			switch {
			case c == 0:
				c = 6
			case c < 0:
				c = 6 + c
			default:
			}
			p = next
			d += c
		}
	}
	return d
}
