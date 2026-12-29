// Package provides utilities for handling integer partitions
package partitions

import (
	"iter"
)

// Returns number of partitions of number
func NumPartitions(n int) int {
	partitions := make([]int, n+1)
	partitions[0], partitions[1] = 1, 1
	for i := 2; i <= n; i++ {
		sum, k, a, b, sgn := 0, 4, 2, 1, 1
		for i >= a {
			sum += sgn*(partitions[i-a] + partitions[i-b])
			a += k + 1
			b += k
			sgn *= -1
			k += 3
		}
		if i >= b {
			sum += sgn*partitions[i-b]
		}
		partitions[i] = sum
	}
	return partitions[n]
}

// Returns number of partitions using modulus for large n
func NumPartitionsMod(n, mod int) int {
      partitions := make([]int, n+1)
      partitions[0], partitions[1] = 1, 1
      for i := 2; i <= n; i++ {
            sum, k, a, b, sgn := 0, 4, 2, 1, 1
            for i >= a {
                  sum += sgn*(partitions[i-a] + partitions[i-b])
                  a += k + 1
                  b += k
                  sgn *= -1
                  k += 3
            }
            if i >= b {
                  sum += sgn*partitions[i-b]
            }
		partitions[i] = sum%mod
      }
      return partitions[n]
}

// Returns array of partition counts up to n with modulus
func PartitionArray(n, mod int) []int {
      partitions := make([]int, n+1)
      partitions[0], partitions[1] = 1, 1
      for i := 2; i <= n; i++ {
            sum, k, a, b, sgn := 0, 4, 2, 1, 1
            for i >= a {
                  sum += sgn*(partitions[i-a] + partitions[i-b])
                  a += k + 1
                  b += k
                  sgn *= -1
                  k += 3
            }
            if i >= b {
                  sum += sgn*partitions[i-b]
            }
            partitions[i] = sum%mod
      }
      return partitions
}

// Generates partitions in ascending arrays with a max integer limit maxInt
func PartitionsIterWithMaxInt(n, maxInt int) iter.Seq[[]int] {
      return func(yield func([]int) bool) {
            dfs := []ArraySum{}
            for i := 1; i <= min(n, maxInt); i++ {
                  dfs = append(dfs, ArraySum{sum: i, arr: []int{i}})
            }
            for len(dfs) > 0 {
                  // Pop
                  as := dfs[len(dfs)-1]
                  dfs = dfs[:len(dfs)-1]

                  // Add to parts if sum equals n
                  if as.sum == n {
                        if !yield(as.arr) {
                              return
                        }
                  }

                  // Add next candidates
                  end := min(as.arr[len(as.arr)-1], n-as.sum)
			end = min(end, maxInt)
                  for i := 1; i <= end; i++ {
                        dfs = append(dfs, as.CopyAdd(i))
                  }
            }
            return
      }
}

// Generates partitions in ascending arrays with a max integer limit maxInt
// and a maximum length of maxLen
func PartitionsIterWithMaxIntMaxLen(n, maxInt, maxLen int) iter.Seq[[]int] {
      return func(yield func([]int) bool) {
            dfs := []ArraySum{}
            for i := 1; i <= min(n, maxInt); i++ {
                  dfs = append(dfs, ArraySum{sum: i, arr: []int{i}})
            }
            for len(dfs) > 0 {
                  // Pop
                  as := dfs[len(dfs)-1]
                  dfs = dfs[:len(dfs)-1]

			// Ignore if over length limit **Not the most efficient method
			// Maybe rewrite this later
			if len(as.arr) > maxLen {
				continue
			}

                  // Add to parts if sum equals n
                  if as.sum == n {
                        if !yield(as.arr) {
                              return
                        }
                  }

                  // Add next candidates
                  end := min(as.arr[len(as.arr)-1], n-as.sum)
                  end = min(end, maxInt)
                  for i := 1; i <= end; i++ {
                        dfs = append(dfs, as.CopyAdd(i))
                  }
            }
            return
      }
}

// Generates arrays of ascending integers of sum n
func PartitionsIter(n int) iter.Seq[[]int] {
	return func(yield func([]int) bool) {
		dfs := []ArraySum{}
		for i := 1; i <= n; i++ {
			dfs = append(dfs, ArraySum{sum: i, arr: []int{i}})
		}
		for len(dfs) > 0 {
			// Pop
			as := dfs[len(dfs)-1]
			dfs = dfs[:len(dfs)-1]

			// Add to parts if sum equals n
			if as.sum == n {
				if !yield(as.arr) {
					return
				}
			}

			// Add next candidates
			end := min(as.arr[len(as.arr)-1], n-as.sum)
			for i := 1; i <= end; i++ {
				dfs = append(dfs, as.CopyAdd(i))
			}
		}
		return
	}
}

type ArraySum struct {
	sum int
	arr []int
}

func (a ArraySum) CopyAdd(num int) ArraySum {
	arr := make([]int, len(a.arr)+1)
	for i, n := range a.arr {
		arr[i] = n
	}
	arr[len(arr)-1] = num
	return ArraySum{a.sum + num, arr}
}
