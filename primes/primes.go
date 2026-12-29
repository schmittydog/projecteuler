// primes provides a sieve like data structure to check for primality,
// to factor, find totients, etc.
package primes

import (
	"iter"
	"math"
	"math/big"
	"sort"
)

const MAXPRIME = 4294967293

// Helpful functions intSqrt, PowMod, GCD, LCM, etc

// Returns integer square root of n
func intSqrt(n int) int {
	return int(math.Sqrt(float64(n)))
}

// Like powmod in python.  63 bit, so limit on mod size
func PowMod(base, exp, mod int) int {
	if mod > 3000000000 {
		panic("Mod too large for function")
	}
	if exp < 0 {
		base = invPowMod(base, mod)
		exp *= -1
	}
	cur := base // a, a^2, a^4, a^8.....
	ret := 1    // return value
	i := 1      // 1, 2, 4, 8.....
	for i <= exp {
		if exp&i != 0 {
			ret *= cur
			ret %= mod
		}
		cur *= cur
		cur %= mod
		i *= 2
	}
	return ret
}

func extendedEuclidean(a, b int) (int, int, int) {
	if b == 0 {
		return a, 1, 0
	}
	g, x, y := extendedEuclidean(b, a%b)
	return g, y, x - (a/b)*y
}

func invPowMod(base, mod int) int {
	g, x, _ := extendedEuclidean(base, mod)
	if g != 1 {
		panic("Base has no inverse of mod")
	}
	return x % mod
}

// Returns greatest common denominator of a, b
func GCD(a, b int) int {
	if a < 0 {
		a *= -1
	}
	if b < 0 {
		b *= -1
	}
	for b > 0 {
		a, b = b, a%b
	}
	return a
}

// Returns least common multiple
func LCM(a, b int) int {
	gcd := GCD(a, b)
	return (a * b) / gcd
}

// Prime Utility Constructor. n is the maximum
// bounds to the prime check
func NewPrimeUtility(n int) *PrimeUtility {
	pu := new(PrimeUtility)
	if n > MAXPRIME {
		n = MAXPRIME
	}
	pu.init(n)
	return pu
}

// General utility for determining primality, factoring, finding
// divisors, totients, and more.  Uses uint16 in sieve to store
// lowest prime factor of number.  Value zero indicates prime.
// This is an Odd Sieve i.e. 0->1, 1->3, 2->5....
type PrimeUtility struct {
	size  int
	sieve []uint16
}

// Initialize the odd factoring sieve
func (p *PrimeUtility) init(n int) {
	// Set logical limit of the sieve
	p.size = n
	// Set the length of odd sieve
	n = (n + 1) / 2
	p.sieve = make([]uint16, n)

	// Populate the sieve with factors
	// primes = 0, composite = lowest factor, 1 = 0
	limit := (intSqrt(p.size) + 1) // 2
	for i := 1; i <= limit; i++ {
		if p.sieve[i] == uint16(0) {
			start := 2 * (i*i + i)
			step := 2*i + 1
			for j := start; j < len(p.sieve); j += step {
				if p.sieve[j] == uint16(0) {
					p.sieve[j] = uint16(2*i + 1)
				}
			}
		}
	}
}

// Returns prime decomposition of n (includes duplicates)
func (p *PrimeUtility) Factors(n int) []int {
	factors := []int{}
	if n < 2 {
		return factors
	}
	for n%2 == 0 {
		factors = append(factors, 2)
		n /= 2
	}
	i := (n - 1) / 2
	for p.sieve[i] != uint16(0) {
		factors = append(factors, int(p.sieve[i]))
		i /= int(p.sieve[i])
	}
	if i != 0 {
		factors = append(factors, 2*i+1)
	}
	// sort.Ints(factors)
	return factors
}

// Returns factor tups, e.g. 100 -> [[2 2] [5 2]]
func (p *PrimeUtility) FactorTups(n int) [][]int {
	if n < 2 {
		return [][]int{}
	}
	factors := p.Factors(n)
	ftups := [][]int{}
	last := factors[0]
	count := 1
	for i := 1; i < len(factors); i++ {
		if factors[i] != last {
			ftups = append(ftups, []int{last, count})
			last = factors[i]
			count = 0
		}
		count++
	}
	ftups = append(ftups, []int{last, count})
	return ftups
}

// Returns the totient of n
func (p *PrimeUtility) Totient(n int) int {
	if n < 3 {
		return 1
	}
	last := 0
	for _, factor := range p.Factors(n) {
		if factor != last {
			n *= factor - 1
			n /= factor
		}
		last = factor
	}
	return n
}

// Carmichael function of n
func (p *PrimeUtility) CarmichaelFunc(n int) int {
	facTups := p.FactorTups(n)
	lambdas := make([]int, len(facTups))
	for i, ft := range facTups {
		n, exp := ft[0], ft[1]
		lambdas[i] = p.Totient(PowMod(n, exp, math.MaxInt64))
		if n == 2 && exp > 2 {
			lambdas[i] = lambdas[i] / 2
		}
	}
	cmf := 1
	for _, lambda := range lambdas {
		cmf = LCM(cmf, lambda)
	}
	return cmf
}

// Returns the reptend length of 1/n
func (p *PrimeUtility) Reptend(n int) int {
	// reduce the terms
	for n%2 == 0 {
		n /= 2
	}
	for n%5 == 0 {
		n /= 5
	}
	if n == 1 {
		return 0
	}

	// Get divisors of totient
	tot := p.Totient(n)
	divs := p.Divisors(tot)
	for _, div := range divs {
		if PowMod(10, div, n) == 1 {
			return div
		}
	}
	return 0
}

// Returns the count of primes below n
func (p *PrimeUtility) PrimesBelowN(n int) int {
	if n < 2 {
		return 0
	}
	idx := (n - 1) / 2
	count := 1
	for i := 1; i <= idx; i++ {
		if p.sieve[i] == uint16(0) {
			count += 1
		}
	}
	return count
}

// Returns the divisor count of n
func (p *PrimeUtility) DivisorCount(n int) int {
	divCount := 1
	cur := 0
	count := 0
	for _, factor := range p.Factors(n) {
		if factor != cur {
			divCount *= (count + 1)
			count = 0
		}
		cur = factor
		count += 1
	}
	divCount *= count + 1
	return divCount
}

// helper for Divisors
func (p *PrimeUtility) divisorHelper(ptups [][]int, idx, div int) []int {
	if idx >= len(ptups) {
		return []int{div}
	}
	divs := []int{}
	f, exp := ptups[idx][0], ptups[idx][1]
	mult := 1
	for x := 0; x <= exp; x++ {
		divs = append(divs, p.divisorHelper(ptups, idx+1, div*mult)...)
		mult *= f
	}
	sort.Ints(divs)
	return divs
}

// Returns a sorted list of the divisors of n
func (p *PrimeUtility) Divisors(n int) []int {
	pTups := p.FactorTups(n)
	return p.divisorHelper(pTups, 0, 1)
}

// Returns true if n is prime else false
func (p *PrimeUtility) IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	return p.sieve[(n-1)/2] == 0
}

// Miller Rabin for < 2**64
func (p *PrimeUtility) MillerRabin(n int) bool {
	return big.NewInt(int64(n)).ProbablyPrime(20)
}

// returns a slice of primes <= n
func (p *PrimeUtility) Primes(n int) []int {
	if n < 2 {
		return []int{}
	}

	limit := (n - 1) / 2
	primes := []int{2}
	for i := 1; i <= limit; i++ {
		if p.sieve[i] == uint16(0) {
			primes = append(primes, 2*i+1)
		}
	}
	return primes
}

// Max value for which the utility was constructed
func (p* PrimeUtility) Size() int {
	return p.size
}

// Returns a prime iterator to N
func (p *PrimeUtility) IterPrimes(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		if n >= 2 {
			if !yield(2) {
				return
			}
		}
		n = (n - 1) / 2
		for i := 1; i <= n; i++ {
			if !(p.sieve[i] == uint16(0)) {
				continue
			}
			if !yield(2*i + 1) {
				return
			}
		}
	}
}
