package code

import (
	"github.com/itsubaki/code/golay"
	"github.com/itsubaki/code/hamming"
)

var (
	_ Code       = (*hamming.Code)(nil)
	_ LinearCode = (*hamming.Code)(nil)
	_ Code       = (*golay.Code)(nil)
	_ LinearCode = (*golay.Code)(nil)
)

type Code interface {
	N() int
	K() int
	D() int
	Encode([]int) []int
	Decode([]int) []int
}

type LinearCode interface {
	Code
	G() [][]int
	H() [][]int
	Syndrome([]int) []int
}
