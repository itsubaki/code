// Package golay implements the (23,12,7) binary Golay code.
package golay

const (
	n = 23
	k = 12
)

type Code struct {
	g      [][]int
	h      [][]int
	errors []uint32
}

// New constructs a (23,12,7) binary Golay code.
func New() *Code {
	g, h := GH()
	c := &Code{
		g:      g,
		h:      h,
		errors: make([]uint32, 1<<(n-k)),
	}

	// Precompute all error patterns of weight 1, 2, and 3
	for i := range n {
		c.add(1 << i)
		for j := i + 1; j < n; j++ {
			c.add(1<<i | 1<<j)
			for k := j + 1; k < n; k++ {
				c.add(1<<i | 1<<j | 1<<k)
			}
		}
	}

	return c
}

func (c *Code) N() int {
	return n
}

func (c *Code) K() int {
	return k
}

func (c *Code) D() int {
	return 7
}

func (c *Code) G() [][]int {
	return c.g
}

func (c *Code) H() [][]int {
	return c.h
}

func (c *Code) Encode(data []int) []int {
	encoded := make([]int, n)
	for i, bit := range data {
		if bit != 1 {
			continue
		}

		for j := range encoded {
			encoded[j] ^= c.g[i][j]
		}
	}

	return encoded
}

func (c *Code) Syndrome(encoded []int) []int {
	s := make([]int, n-c.K())
	for i := range s {
		for j, bit := range encoded {
			s[i] ^= bit & c.h[i][j]
		}
	}

	return s
}

func (c *Code) Decode(encoded []int) []int {
	var word uint32
	for i, bit := range encoded {
		word |= uint32(bit) << i
	}

	word ^= c.errors[c.syndrome(word)]
	data := make([]int, c.K())
	for i := range data {
		data[i] = int(word >> i & 1)
	}

	return data
}

func (c *Code) add(e uint32) {
	c.errors[c.syndrome(e)] = e
}

func (c *Code) syndrome(word uint32) int {
	var s int
	for i, row := range c.h {
		var bit uint32
		for j, value := range row {
			bit ^= (word >> j & 1) & uint32(value)
		}

		s |= int(bit) << i
	}

	return s
}

func GH() (G, H [][]int) {
	const parityBits = n - k

	G = make([][]int, k)
	for i := range G {
		r := uint32(1) << (parityBits + i)
		for j := n - 1; j >= parityBits; j-- {
			if r&(1<<j) != 0 {
				r ^= 0xc75 << (j - parityBits)
			}
		}

		G[i] = make([]int, n)
		G[i][i] = 1
		for j := range parityBits {
			G[i][k+j] = int(r >> j & 1)
		}
	}

	H = make([][]int, parityBits)
	for i := range H {
		H[i] = make([]int, n)
		for j := range k {
			H[i][j] = G[j][k+i]
		}

		H[i][k+i] = 1
	}

	return G, H
}
