package pythags

import (
	"iter"
	"sort"
)

func GCD(a, b int) int {
      for b > 0 {
            a, b = b, a%b
      }
      return a
}

// Pythagorean triplet generator to max leg value m
func PythagPrimitives(m int) iter.Seq[[]int] {
	return func(yield func([]int) bool) {
		for i := 1; i*i+2*i <= m; i += 2 {
			for j := i + 2; i*j <= m; j += 2 {
				if GCD(i, j) != 1 {
					continue
				}
				arr := []int{i * j, (j*j - i*i) / 2, (j*j + i*i) / 2}
				sort.Ints(arr)
				if arr[2] > m {
					break
				}
				if !yield(arr) {
					return
				}
			}
		}
		return
	}
}
