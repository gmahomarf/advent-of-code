package main

import (
	"advent-of-code/2026/util"
	"advent-of-code/2026/util/input"
	"advent-of-code/2026/util/sets"
	"fmt"
	"log"
	"maps"
	"math"
	"math/rand"
	"slices"
	"strings"
)

func main() {
	p1()
	p2()
}

type Light struct {
	id  string
	pos Point
}

type Point struct {
	x int
	y int
}

func p1() {
	lightsMap := make(map[string][]string)
	for line := range input.InputLines() {
		idx := strings.Index(line, "-")
		k := line[:idx]
		v := strings.Split(line[idx+1:], ",")
		light, ok := lightsMap[k]
		if !ok {
			light = make([]string, 0, 4)
		}
		for _, l := range v {
			if _, ok := lightsMap[l]; !ok {
				lightsMap[l] = make([]string, 0, 4)
			}
			lightsMap[l] = append(lightsMap[l], k)
			light = append(light, l)
		}
		lightsMap[k] = light
	}

	// Find a corner
	var currentLight string
	for k, v := range maps.All(lightsMap) {
		if len(v) == 2 {
			currentLight = k
			break
		}
	}

	lightsCount := len(lightsMap)
	steps := int(math.Sqrt(float64(lightsCount))) / 2

	// Move diagonally for `steps` steps to find center
	seen := make(sets.Set[string], lightsCount)
	for range steps {
		seen.Add(currentLight)
		siblings := make([]string, 0, 2)
		for _, l := range lightsMap[currentLight] {
			if seen.Has(l) {
				continue
			}

			seen.Add(l)
			siblings = append(siblings, l)
		}

		if len(siblings) != 2 {
			log.Fatalf("Length: %d", len(siblings))
		}

		for _, s := range lightsMap[siblings[0]] {
			if !seen.Has(s) && slices.Contains(lightsMap[siblings[1]], s) {
				currentLight = s
				break
			}
		}
	}

	fmt.Println(currentLight)
}

// var objective = "7"
// var referencePoints = map[string]Point{
// 	"1":       {11, 20},
// 	"2":       {10, 22},
// 	"3":       {12, 20},
// 	objective: {-1, -1},
// }

var objective = "2026"
var referencePoints = map[string]Point{
	"1":       {47, 30},
	"2":       {29, 59},
	"3":       {56, 35},
	objective: {-1, -1}, // Used only for iteration
}

func p2() {
	lightsMap := make(map[string][]string)
	for line := range input.InputLines() {
		idx := strings.Index(line, "-")
		k := line[:idx]
		v := strings.Split(line[idx+1:], ",")
		light, ok := lightsMap[k]
		if !ok {
			light = make([]string, 0, 4)
		}
		for _, l := range v {
			if _, ok := lightsMap[l]; !ok {
				lightsMap[l] = make([]string, 0, 4)
			}
			lightsMap[l] = append(lightsMap[l], k)
			light = append(light, l)
		}
		lightsMap[k] = light
	}

	// Find corners
	corners := make([]string, 0, 4)
	for k, v := range maps.All(lightsMap) {
		if len(v) == 2 {
			corners = append(corners, k)
			// util.DebugPrint(k)
			// break
		}
	}

	// Pick a random corner to ensure I test
	// all...CORNER CASES! I crack myself up...
	corner := corners[rand.Intn(4)]
	lightsCount := len(lightsMap)
	length := int(math.Sqrt(float64(lightsCount)))

	// Assume corner is 0,0 and find coords for all lights
	// one row at a time
	coords := make(map[string]Point)
	coords[corner] = Point{0, 0}

	firstInRow := corner
	for y := range length {
		currentLight := firstInRow
		coords[currentLight] = Point{0, y}
		for x := 1; x < length; x++ {

			// Find next in row
			var nextInRow string
			for _, l := range lightsMap[currentLight] {
				if _, ok := coords[l]; !ok && slices.ContainsFunc(lightsMap[l], func(s string) bool {
					c, ok := coords[s]
					return ok && (y == 0 && len(lightsMap[l]) < 4 || c.y == y-1)
				}) {
					nextInRow = l
					break
				}
			}

			coords[nextInRow] = Point{x, y}
			if coords[currentLight].x == 0 {
				for _, sibling := range lightsMap[currentLight] {
					if _, ok := coords[sibling]; !ok && sibling != nextInRow {
						firstInRow = sibling
						break
					}
				}
			}

			currentLight = nextInRow
		}
	}

	dxR := referencePoints["1"].x - referencePoints["3"].x
	dyR := referencePoints["1"].y - referencePoints["3"].y
	dxC := coords["1"].x - coords["3"].x
	dyC := coords["1"].y - coords["3"].y

	// Test for flip
	// Both
	if dxC == dyR && dyC == dxR {
		util.DebugPrint("Flipping both!\n")
		for k := range referencePoints {
			util.DebugPrint(coords[k])
			v := coords[k]
			coords[k] = Point{v.y, v.x}
			util.DebugPrintln(" =>", coords[k])
		}
	} else
	// horizontal
	if dxC == -dxR && dyC == dyR {
		util.DebugPrint("Flipping horizontally!")
		for k := range referencePoints {
			util.DebugPrint(coords[k])
			v := coords[k]
			coords[k] = Point{length - v.x - 1, v.y}
			util.DebugPrintln(" =>", coords[k])
		}
	} else
	// vertical
	if dxC == dxR && dyC == -dyR {
		util.DebugPrint("Flipping vertically!")
		for k := range referencePoints {
			util.DebugPrint(coords[k])
			v := coords[k]
			coords[k] = Point{v.x, length - v.y - 1}
			util.DebugPrintln(" =>", coords[k])
		}
	}

	dxC = coords["1"].x - coords["3"].x
	dyC = coords["1"].y - coords["3"].y

	// Test for rotation
	// -90 deg CW
	if dxC == dyR && dyC == -dxR {
		util.DebugPrint("Rotating 90")
		for k := range referencePoints {
			util.DebugPrint(coords[k])
			v := coords[k]
			coords[k] = Point{length - v.y - 1, v.x}
			util.DebugPrintln(" =>", coords[k])
		}
	} else
	// 90 deg CW
	if dxC == -dyR && dyC == dxR {
		util.DebugPrint("Rotating -90")
		for k := range referencePoints {
			util.DebugPrint(coords[k])
			v := coords[k]
			coords[k] = Point{v.y, length - v.x - 1}
			util.DebugPrintln(" =>", coords[k])
		}
	} else
	// 180 deg
	if dxC == -dxR && dyC == -dyR {
		util.DebugPrint("Rotating 180")
		for k := range referencePoints {
			util.DebugPrint(coords[k])
			v := coords[k]
			coords[k] = Point{length - v.x - 1, length - v.y - 1}
			util.DebugPrintln(" =>", coords[k])
		}
	}

	dxRC := referencePoints["1"].x - coords["1"].x
	dyRC := referencePoints["1"].y - coords["1"].y

	if util.Debug() {
		for k, v := range referencePoints {
			if k != objective {
				p := coords[k]
				util.DebugPrintf("ref %s (%d,%d)\n", k, v.x, v.y)
				util.DebugPrintf("(%d,%d)\n", p.x+dxRC, p.y+dyRC)
			}
		}
	}

	p := coords[objective]
	fmt.Printf("\n%s (%d,%d)\n", objective, p.x+dxRC, p.y+dyRC)
}
