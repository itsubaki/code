// Package steane implements the [[7,1,3]] quantum CSS code using state vectors.
// Qubit j is bit j of a state-vector index (qubit 0 is the least significant
// bit). Syndrome measurement is ideal: measurement and recovery introduce no
// additional noise. Inputs must be normalized, finite state vectors; invalid
// inputs panic. Operations leave their inputs unchanged.
package steane

import (
	"math"
	"math/bits"
	"math/rand/v2"
)

const (
	n = 7
	k = 1
	d = 3
)

// Each mask is a row of the classical Hamming parity-check matrix. The same
// rows define both the X and Z stabilizers; their pairwise dot products vanish.
var checks = [3]int{
	0b1111000,
	0b1100110,
	0b1010101,
}

// The rows of checks are independent. Including or excluding each row gives
// 2^len(checks) distinct basis states in each logical basis superposition.
const superpositionTerms = 1 << len(checks)

type Code struct{}

func New() *Code {
	return &Code{}
}

func (c *Code) N() int {
	return n
}

func (c *Code) K() int {
	return k
}

func (c *Code) D() int {
	return d
}
func (c *Code) H() [][]int {
	h := make([][]int, len(checks))
	for i, mask := range checks {
		h[i] = make([]int, n)
		for j := range n {
			h[i][j] = mask >> j & 1
		}
	}

	return h
}

func (c *Code) Encode(data []complex128) []complex128 {
	scale := complex(1/math.Sqrt(float64(superpositionTerms)), 0)
	state := make([]complex128, 1<<n)
	for word := range superpositionTerms {
		index := span(word)
		state[index] = data[0] * scale
		state[index^127] = data[1] * scale
	}

	return state
}

func (c *Code) Decode(state []complex128) []complex128 {
	state = c.Correct(state)
	scale := complex(1/math.Sqrt(float64(superpositionTerms)), 0)
	data := make([]complex128, 1<<k)
	for word := range superpositionTerms {
		index := span(word)
		data[0] += state[index] * scale
		data[1] += state[index^127] * scale
	}

	return data
}

func (c *Code) Correct(state []complex128) []complex128 {
	syndrome, measured := c.Measure(state)
	return pauli(measured, correction(syndrome[:3]), correction(syndrome[3:]))
}

func (c *Code) Measure(state []complex128) ([]int, []complex128) {
	state = append([]complex128(nil), state...)
	syndrome := make([]int, 2*len(checks))
	for i := range syndrome {
		mask := checks[i%len(checks)]
		x, z := 0, mask
		if i >= len(checks) {
			x, z = mask, 0
		}

		transformed := pauli(state, x, z)
		plus := make([]complex128, len(state))
		minus := make([]complex128, len(state))

		var plusNorm, minusNorm float64
		for j := range plus {
			plus[j] = (state[j] + transformed[j]) / 2
			minus[j] = (state[j] - transformed[j]) / 2
			plusNorm += abs2(plus[j])
			minusNorm += abs2(minus[j])
		}

		norm := plusNorm
		if minusNorm == 0 || rand.Float64()*(plusNorm+minusNorm) < plusNorm {
			state = plus
		} else {
			syndrome[i] = 1
			state = minus
			norm = minusNorm
		}

		divisor := complex(math.Sqrt(norm), 0)
		for j := range state {
			state[j] /= divisor
		}
	}

	return syndrome, state
}

func pauli(state []complex128, x, z int) []complex128 {
	out := make([]complex128, len(state))
	for i, amp := range state {
		if bits.OnesCount(uint(i&z))%2 != 0 {
			amp = -amp
		}

		out[i^x] = amp
	}

	return out
}

func correction(syndrome []int) int {
	pos := syndrome[0]*4 + syndrome[1]*2 + syndrome[2]
	if pos == 0 {
		return 0
	}

	return 1 << (pos - 1)
}

func span(word int) int {
	var index int
	for i, mask := range checks {
		if word>>i&1 != 0 {
			index ^= mask
		}
	}

	return index
}

func abs2(value complex128) float64 {
	return real(value)*real(value) + imag(value)*imag(value)
}
