package hamming

const d = 3

type Code struct {
	n int
	k int
	g [][]int
	h [][]int
}

func New(n, k int) *Code {
	g, h := GH(n, k)
	return &Code{
		n: n,
		k: k,
		g: g,
		h: h,
	}
}

func (c *Code) N() int {
	return c.n
}

func (c *Code) K() int {
	return c.k
}

func (c *Code) D() int {
	return d
}

func (c *Code) G() [][]int {
	return c.g
}

func (c *Code) H() [][]int {
	return c.h
}

func (c *Code) Syndrome(encoded []int) []int {
	s := make([]int, c.n-c.k)
	for i := range s {
		for j := range c.n {
			s[i] ^= encoded[j] & c.h[i][j]
		}
	}

	return s
}

func (c *Code) Encode(data []int) []int {
	encoded := make([]int, c.n)
	for i := range c.k {
		if data[i] == 1 {
			for j := range c.n {
				encoded[j] ^= c.g[i][j]
			}
		}
	}

	return encoded
}

func (c *Code) Decode(encoded []int) []int {
	s := c.Syndrome(encoded)
	data := make([]int, c.k)
	copy(data, encoded[:c.k])

	for j := range c.k {
		match := true
		for i := range s {
			if s[i] != c.h[i][j] {
				match = false
				break
			}
		}

		if match {
			data[j] ^= 1
			break
		}
	}

	return data
}

func GH(n, k int) (G, H [][]int) {
	m := n - k

	H = make([][]int, m)
	for i := range H {
		H[i] = make([]int, n)
	}

	for i := range m {
		H[i][k+i] = 1
	}

	var col int
	for value := 1; value <= n && col < k; value++ {
		if value&(value-1) == 0 {
			continue
		}

		for row := range m {
			H[row][col] = (value >> row) & 1
		}

		col++
	}

	G = make([][]int, k)
	for i := range k {
		G[i] = make([]int, n)
		G[i][i] = 1

		for j := range m {
			G[i][k+j] = H[j][i]
		}
	}

	return G, H
}
