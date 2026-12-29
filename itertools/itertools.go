// Generic functions like python itertools
package itertools

import (
	"cmp"
	"iter"
)

// Returns a copied slice
func copySlice[T any](s []T) []T {
	newSlice := make([]T, len(s))
	for i := 0; i < len(s); i++ {
		newSlice[i] = s[i]
	}
	return newSlice
}

// Pops item at index out and returns new slice
func popSlice[T any](items []T, idx int) []T {
	elems := []T{}
	for i := 0; i < len(items); i++ {
		if i == idx {
			continue
		}
		elems = append(elems, items[i])
	}
	return elems
}

// Utility function to transform slice
func indexSlice[T any](items []T, indices []int) []T {
	t := make([]T, len(indices))
	for i, v := range indices {
		t[i] = items[v]
	}
	return t
}

func reverse[T any](items []T) {
	half := len(items) / 2
	l := len(items)
	for i := 0; i < half; i++ {
		items[i], items[l-1-i] = items[l-1-i], items[i]
	}
}

func nextPermutation[T cmp.Ordered](items []T) bool {
	n := len(items)

	i := n - 2
	for i >= 0 && items[i] >= items[i+1] {
		i--
	}
	if i < 0 {
		return false
	}

	j := n - 1
	for items[j] <= items[i] {
		j--
	}

	items[i], items[j] = items[j], items[i]

	reverse(items[i+1:])

	return true
}

// Lexicographical permutations, starts from current sort position
// If slice is not sorted, you will not get a full run.  If you don't
// want to sort slice before operations, use and index slice 0,1,2...len(slice)-1
// to construct your permutations
func Permutations[T cmp.Ordered](items []T) iter.Seq[[]T] {
	elems := copySlice(items)
	return func(yield func([]T) bool) {
		if !yield(elems) {
			return
		}
		for nextPermutation(elems) {
			if !yield(elems) {
				return
			}
		}
	}
}

// 1st array is 0th
func NthPermutation[T any](items []T, n int) []T {
	// Initialize factorials and indices
	// Assumes slice starts from sorted state
	length := len(items)
	facts := []int{1}
	indices := []int{}
	for n := 1; n <= length; n++ {
		facts = append(facts, facts[len(facts)-1]*n)
		indices = append(indices, n-1)
	}

	// 0 indexed
	n %= facts[len(facts)-1]
	nth := []T{}
	for i := 0; i < length; i++ {
		f := facts[length-1-i]
		q, r := n/f, n%f
		nth = append(nth, items[q])
		items = popSlice(items, q)
		n = r
	}
	return nth
}

// Get all combinations of items in groups of r length
func Combinations[T any](items []T, r int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		n := len(items)
		indices := make([]int, r)
		for i := 0; i < r; i++ {
			indices[i] = i
		}
		maxes := make([]int, r)
		for i := 0; i < r; i++ {
			maxes[i] = n - r + i
		}
		if !yield(indexSlice(items, indices)) {
			return
		}

		for {
			i := r - 1
			for i >= 0 && indices[i] == maxes[i] {
				i--
			}
			if i < 0 {
				return
			}
			indices[i]++
			for j := i + 1; j < r; j++ {
				indices[j] = indices[j-1] + 1
			}
			if !yield(indexSlice(items, indices)) {
				return
			}
		}
		return
	}
}

// Returns all sets of items 2^(len(items))
func PowerSet[T any](items []T) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		l := len(items)
		for i := 0; i < l; i++ {
			for s := range Combinations(items, i) {
				if !yield(s) {
					return
				}
			}
		}
		return
	}
}
