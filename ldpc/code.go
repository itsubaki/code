// Package ldpc implements binary linear codes from sparse parity-check matrices.
package ldpc

type Code struct {
	n    int
	g    [][]int
	h    [][]int
	data []int
	rows [][]int
	cols [][]int
}

func New(H [][]int) *Code {
	c := &Code{
		n: len(H[0]),
		h: clone(H),
	}

	c.rows = make([][]int, len(H))
	c.cols = make([][]int, c.n)
	for i, row := range c.h {
		for j, bit := range row {
			if bit != 1 {
				continue
			}

			c.rows[i] = append(c.rows[i], j)
			c.cols[j] = append(c.cols[j], i)
		}
	}

	r := clone(c.h)
	var pivots []int
	for col := 0; col < c.n; col++ {
		rank := len(pivots)
		pivot := rank
		for pivot < len(r) && r[pivot][col] == 0 {
			pivot++
		}

		if pivot == len(r) {
			c.data = append(c.data, col)
			continue
		}

		r[rank], r[pivot] = r[pivot], r[rank]
		for i := range r {
			if i == rank || r[i][col] == 0 {
				continue
			}

			for j := col; j < c.n; j++ {
				r[i][j] ^= r[rank][j]
			}
		}

		pivots = append(pivots, col)
	}

	c.g = make([][]int, len(c.data))
	for i, col := range c.data {
		c.g[i] = make([]int, c.n)
		c.g[i][col] = 1

		for j, pivot := range pivots {
			c.g[i][pivot] = r[j][col]
		}
	}

	return c
}

func (c *Code) N() int {
	return c.n
}

func (c *Code) K() int {
	return len(c.data)
}

// D returns -1 because the minimum distance has not been computed.
func (c *Code) D() int {
	return -1
}

func (c *Code) G() [][]int {
	return clone(c.g)
}

func (c *Code) H() [][]int {
	return clone(c.h)
}

func (c *Code) Encode(data []int) []int {
	encoded := make([]int, c.n)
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
	return c.syndrome(encoded)
}

func (c *Code) syndrome(encoded []int) []int {
	s := make([]int, len(c.rows))
	for i, row := range c.rows {
		for _, j := range row {
			s[i] ^= encoded[j]
		}
	}

	return s
}

func (c *Code) Decode(encoded []int) []int {
	data, _ := c.DecodeWithStatus(encoded)
	return data
}

func (c *Code) DecodeWithStatus(encoded []int) ([]int, bool) {
	word := append([]int(nil), encoded...)
	var converged bool

	for iteration := range c.n {
		s := c.syndrome(word)
		converged = true
		for _, bit := range s {
			if bit != 0 {
				converged = false
				break
			}
		}

		if converged || iteration == c.n {
			break
		}

		best, score := -1, 0
		for j, checks := range c.cols {
			var unsatisfied int
			for _, i := range checks {
				unsatisfied += s[i]
			}

			if unsatisfied > len(checks)/2 && unsatisfied > score {
				best, score = j, unsatisfied
			}
		}

		if best == -1 {
			break
		}

		word[best] ^= 1
	}

	data := make([]int, c.K())
	for i, j := range c.data {
		data[i] = word[j]
	}

	return data, converged
}

func clone(matrix [][]int) [][]int {
	copy := make([][]int, len(matrix))
	for i, row := range matrix {
		copy[i] = append([]int(nil), row...)
	}

	return copy
}
