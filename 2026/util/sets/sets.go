package sets

import (
	"iter"
	"slices"
)

type SetItem[V comparable] interface {
	GetId() V
}

type Set[V comparable] map[V]interface{}

func (s Set[V]) Has(v V) bool {
	_, ok := s[v]

	return ok
}

func (s Set[V]) Add(v V) Set[V] {
	s[v] = nil
	return s
}

func (s Set[V]) Remove(v V) Set[V] {
	delete(s, v)
	return s
}

func Permutations[V any](set []V, size int) iter.Seq[[]V] {
	return func(yield func([]V) bool) {
		n := len(set)
		r := size
		if size > n {
			return
		}

		indices := make([]int, n)
		for i := range indices {
			indices[i] = i
		}
		cycles := make([]int, n-r+1)
		for i := n; i > n-r; i-- {
			cycles[n-i] = i
		}

		if !yield(set[0:r]) {
			return
		}

		for n > 0 {
			yielded := false
			for i := r - 1; i > -1; i-- {
				cycles[i] -= 1
				if cycles[i] == 0 {
					n1 := slices.Clone(indices[i+1:])
					n2 := slices.Clone(indices[i : i+1])

					indices = slices.Delete(indices, i, n)
					indices = slices.Concat(indices, n1, n2)
					cycles[i] = n - i
				} else {
					j := cycles[i]
					indices[i], indices[len(indices)-j] = indices[len(indices)-j], indices[i]
					t := make([]V, r)
					for i, n := range indices[0:r] {
						t[i] = set[n]
					}
					if !yield(t) {
						return
					}
					yielded = true
					break
				}
			}

			if !yielded {
				return
			}
		}
	}
}

func PermutationsWithDupes[V any](set []V, n int) iter.Seq[[]V] {
	return func(yield func([]V) bool) {
		if n == 1 {
			for _, item := range set {
				if !yield([]V{item}) {
					return
				}
			}
		} else {
			for i := range set {
				for rr := range PermutationsWithDupes(set[:], n-1) {
					if !yield(slices.Concat(set[i:i+1], rr)) {
						return
					}
				}
			}
		}
	}
}
