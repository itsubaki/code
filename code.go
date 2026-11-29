package code

import (
	"github.com/itsubaki/code/golay"
	"github.com/itsubaki/code/hamming"
	"github.com/itsubaki/code/ldpc"
	"github.com/itsubaki/code/steane"
)

var (
	_ Code[int]   = (*hamming.Code)(nil)
	_ Code[int]   = (*golay.Code)(nil)
	_ Code[int]   = (*ldpc.Code)(nil)
	_ LinearCode  = (*hamming.Code)(nil)
	_ LinearCode  = (*golay.Code)(nil)
	_ LinearCode  = (*ldpc.Code)(nil)
	_ QuantumCode = (*steane.Code)(nil)
)

// Code describes a classical binary code (int) or a quantum state-vector code
// (complex128). Implementations document their input sizes and conventions.
type Code[T int | complex128] interface {
	N() int
	K() int
	// D returns the minimum distance, or -1 if it is unknown.
	D() int
	Encode([]T) []T
	Decode([]T) []T
}

type LinearCode interface {
	Code[int]
	G() [][]int
	H() [][]int
	Syndrome([]int) []int
}

// QuantumCode encodes and decodes pure quantum states represented by normalized
// complex amplitudes. Encode maps 2^K amplitudes to 2^N amplitudes; Decode performs
// error correction and returns 2^K amplitudes, up to an overall phase.
// Implementations document their basis ordering and correctable errors.
type QuantumCode = Code[complex128]
