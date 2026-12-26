package stacks

import "slices"

type Stack[V any] []V

func (s Stack[V]) Push(v ...V) Stack[V] {
	return append(s, v...)
}

func (s Stack[V]) Pop() (Stack[V], V) {
	r := s[len(s)-1]
	return slices.Delete(s, len(s)-1, len(s)), r
}

func (s Stack[V]) Peek() V {
	return s[len(s)-1]
}
