package code

import (
	"github.com/itsubaki/code/golay"
	"github.com/itsubaki/code/hamming"
	"github.com/itsubaki/code/ldpc"
)

var (
	_ Code       = (*hamming.Code)(nil)
	_ Code       = (*golay.Code)(nil)
	_ Code       = (*ldpc.Code)(nil)
	_ LinearCode = (*hamming.Code)(nil)
	_ LinearCode = (*golay.Code)(nil)
	_ LinearCode = (*ldpc.Code)(nil)
)

type Code interface {
	N() int
	K() int
	// D returns the minimum distance, or -1 if it is unknown.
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
