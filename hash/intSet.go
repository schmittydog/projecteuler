// Package provides a faster option to inbuild golang map
// for faster handling of integer set operations 
package hash

import (
	"iter"
	"math"
)

func GetMinMax(nums []int) (int, int) {
      mini, maxi := math.MaxInt64, math.MinInt64
      for _, n := range nums {
            mini = min(mini, n)
            maxi = max(maxi, n)
      }
	return mini, maxi
}

func NewIntSetFromSlice(s []int) *IntSet {
	mini, maxi := GetMinMax(s)
	iSet := NewIntSet(mini, maxi)
	for _, n := range s {
		iSet.Add(n)
	}
	return iSet
}

func NewIntSet(mini, maxi int) *IntSet {
	i := new(IntSet)
	i.Min, i.Max = mini, maxi
	i.Array = make([]uint32, (i.Max-i.Min+1)>>5+1)
	return i
}

// Fast Hash for data ranges (max - min) < 10_000_000
// Fixed range, so know your input
type IntSet struct {
	Min   int
	Max   int
	Size  int
	Array []uint32
}

func (i *IntSet) BitIsSet(n int) bool {
	idx := uint32(n - i.Min)
	index, shift := idx>>5, uint32(1)<<(idx&31)
	return i.Array[index]&shift > 0
}

func (i *IntSet) SetBit(n int) {
	idx := uint32(n - i.Min)
	index, shift := idx>>5, uint32(1)<<(idx&31)
	i.Array[index] |= shift
}

func (i *IntSet) ZeroBit(n int) {
	idx := uint32(n - i.Min)
	index, shift := idx>>5, uint32(1)<<(idx&31)
	i.Array[index] ^= shift
}

func (i *IntSet) Remove(n int) {
	if i.BitIsSet(n) {
		i.Size--
		i.ZeroBit(n)
	}
}

func (i *IntSet) Add(n int) {
	if !i.BitIsSet(n) {
		i.Size++
		i.SetBit(n)
	}
}

func (i *IntSet) Contains(n int) bool {
	if n < i.Min || n > i.Max {
		return false
	}
	return i.BitIsSet(n)
}

func (i *IntSet) Len() int {
	return i.Size
}

func (i *IntSet) Iter() iter.Seq[int] {
	return func(yield func(int) bool) {
		for j := i.Min; j <= i.Max; j++ {
			if i.BitIsSet(j) {
				if !yield(j) {
					return
				}
			}
		}
	}
}
