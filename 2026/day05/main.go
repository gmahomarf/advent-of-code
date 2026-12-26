package main

import (
	"advent-of-code/2026/util/input"
	"advent-of-code/2026/util/stacks"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// var DEBUG = 1
var DEBUG = 0

type ButtonFn func(int) int

type Button struct {
	Fn    ButtonFn
	Label string
}

type BS struct {
	Button Button
	Value  int
}

func main() {
	input := input.InputAsSingleLine()
	re, err := regexp.Compile(`[^\[\] ]+`)
	if err != nil {
		log.Fatal(err)
	}
	buttons := mapButtons(re, input)
	p1(buttons[:])
	p2(buttons[:])
}

func p1(buttons []Button) {
	s := doTheThing(buttons[:], 3)
	fmt.Println(s)
}

func p2(buttons []Button) {
	s := doTheThing(buttons[:], 0)
	fmt.Println(s)
}

func doTheThing(buttons []Button, limit int) int {
	btnCount := len(buttons)
	resultsMap := make(map[int]int)
	btnMap := make(map[string]int, btnCount)
	for i, b := range buttons {
		btnMap[b.Label] = i
	}
	stack := make(stacks.Stack[BS], 1, 10)
	stack[0] = BS{
		buttons[0],
		0,
	}
	var op BS
	memo := make(map[string]interface{})
	for len(stack) > 0 {
		stack, op = stack.Pop()
		r := op.Button.Fn(op.Value)
		var l int
		if limit < 1 {
			l = 0
		} else {
			l = len(stack)
		}
		memK := fmt.Sprintf("%d#%s#%d", op.Value, op.Button.Label, l)
		if _, ok := memo[memK]; ok {
			idx := btnMap[op.Button.Label]
			if idx < btnCount-1 {
				stack = stack.Push(BS{
					buttons[idx+1],
					op.Value,
				})
				debug(stack[:])
			}
			continue
		}
		memo[memK] = nil
		if r != op.Value {
			if limit < 1 || len(stack) < limit-1 {
				stack = stack.Push(op, BS{
					buttons[0],
					r,
				})
				debug(stack[:])
			} else if len(stack) == limit-1 {
				idx := btnMap[op.Button.Label]
				if idx < btnCount-1 {
					stack = stack.Push(BS{
						buttons[idx+1],
						op.Value,
					})
				}
				debug(stack[:])
			}
			resultsMap[r]++
		} else {
			idx := btnMap[op.Button.Label]
			if idx < btnCount-1 {
				// if limit < 1 || len(stack) < limit {
				stack = stack.Push(BS{
					buttons[idx+1],
					op.Value,
				})
				debug(stack[:])
				// }
			}
		}
	}

	s := 0
	for k := range resultsMap {
		s += k
	}
	return s
}

func mapButtons(re *regexp.Regexp, input string) []Button {
	buttons := make([]Button, 0, 10)
	for _, btn := range re.FindAllString(input, -1) {
		if btn == "oct" {
			buttons = append(buttons, Button{octal, btn})
		} else if btn == "bksp" {
			buttons = append(buttons, Button{backspace, btn})
		} else if len(btn) == 1 {
			buttons = append(buttons, Button{concat(btn), btn})
		} else if btn[0] == '*' {
			buttons = append(buttons, Button{multiply(btn[1:]), btn})
		} else if btn[0] == '/' {
			buttons = append(buttons, Button{divide(btn[1:]), btn})
		} else if strings.Contains(btn, "->") {
			buttons = append(buttons, Button{replace(btn[0:1], btn[len(btn)-1:]), btn})
		}
	}
	return buttons
}

func octal(s int) int {
	o := fmt.Sprintf("%o", s)
	if len(o) > 4 {
		return s
	}
	n, _ := strconv.Atoi(o)
	return n
}

func backspace(s int) int {
	if s < 10 {
		return 0
	}
	return s / 10
}

func concat(s string) ButtonFn {
	sn, _ := strconv.Atoi(s)
	return func(o int) int {
		if o == 0 {
			return sn
		}

		if o > 999 {
			return o
		}

		return o*10 + sn
	}
}

func multiply(by string) ButtonFn {
	byn, _ := strconv.Atoi(by)
	return func(s int) int {
		r := s * byn
		if r > 9999 {
			return s
		}
		return r
	}
}

func divide(by string) ButtonFn {
	byn, _ := strconv.Atoi(by)
	return func(s int) int {
		return s / byn
	}
}

func replace(from string, to string) ButtonFn {
	return func(s int) int {
		n, _ := strconv.Atoi(strings.ReplaceAll(fmt.Sprintf("%d", s), from, to))
		return n
	}
}

func debug(stack stacks.Stack[BS]) {
	if DEBUG == 0 {
		return
	}
	for _, bs := range stack {
		fmt.Fprintf(os.Stderr, "%d+[%s]:%d, ", bs.Value, bs.Button.Label, bs.Button.Fn(bs.Value))
	}
	os.Stderr.WriteString("\n")
}
