package golay_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/itsubaki/code/golay"
	"github.com/itsubaki/code/matrix"
)

func Example() {
	c := golay.New()
	data := []int{1, 0, 1, 1, 0, 0, 1, 0, 1, 0, 0, 1}

	encoded := c.Encode(data)
	encoded[0] ^= 1
	encoded[10] ^= 1
	encoded[22] ^= 1

	fmt.Println(c.Decode(encoded))
	// Output: [1 0 1 1 0 0 1 0 1 0 0 1]
}

func TestNew(t *testing.T) {
	cases := []struct {
		name string
		n    int
		k    int
		d    int
	}{
		{
			name: "binaryGolay",
			n:    23,
			k:    12,
			d:    7,
		},
	}

	for _, c := range cases {
		code := golay.New()
		if code.N() != c.n || code.K() != c.k || code.D() != c.d {
			t.Errorf("%s: parameters = (%d,%d,%d), want (%d,%d,%d)", c.name, code.N(), code.K(), code.D(), c.n, c.k, c.d)
		}

		if len(code.G()) != c.k || len(code.H()) != c.n-c.k {
			t.Fatalf("%s: incorrect matrix dimensions", c.name)
		}

		for _, row := range code.G() {
			if len(row) != c.n {
				t.Fatalf("%s: generator row length = %d, want %d", c.name, len(row), c.n)
			}
		}

		for _, row := range code.H() {
			if len(row) != c.n {
				t.Fatalf("%s: parity-check row length = %d, want %d", c.name, len(row), c.n)
			}
		}

		if got := matrix.MatMul(code.G(), matrix.Transpose(code.H())); !matrix.IsZero(got) {
			t.Errorf("%s: G H^T = %v, want zero", c.name, got)
		}
	}
}

func TestEncode(t *testing.T) {
	cases := []struct {
		name string
		data []int
		want []int
	}{
		{
			name: "zero",
			data: []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			want: []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			name: "firstBit",
			data: []int{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			want: []int{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 1, 1, 1, 0, 0, 0, 1},
		},
		{
			name: "ones",
			data: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
			want: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		},
	}

	code := golay.New()
	for _, c := range cases {
		data := slices.Clone(c.data)
		if got := code.Encode(data); !slices.Equal(got, c.want) {
			t.Errorf("%s: Encode() = %v, want %v", c.name, got, c.want)
		}

		if !slices.Equal(data, c.data) {
			t.Errorf("%s: Encode mutated input", c.name)
		}
	}
}

func TestSyndrome(t *testing.T) {
	cases := []struct {
		name    string
		encoded []int
		want    []int
	}{
		{
			name:    "codeword",
			encoded: []int{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 1, 1, 1, 0, 0, 0, 1},
			want:    []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			name:    "dataError",
			encoded: []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 1, 1, 1, 0, 0, 0, 1},
			want:    []int{1, 0, 1, 0, 1, 1, 1, 0, 0, 0, 1},
		},
		{
			name:    "parityError",
			encoded: []int{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0, 1, 1, 1, 0, 0, 0, 0},
			want:    []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		},
		{
			name:    "twoParityErrors",
			encoded: []int{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 1, 1, 0, 0, 0, 0},
			want:    []int{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		},
	}

	code := golay.New()
	for _, c := range cases {
		if got := code.Syndrome(c.encoded); !slices.Equal(got, c.want) {
			t.Errorf("%s: Syndrome() = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestDecode(t *testing.T) {
	cases := []struct {
		name string
		want []int
	}{
		{
			name: "zero",
			want: []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			name: "mixed",
			want: []int{1, 0, 1, 1, 0, 0, 1, 0, 1, 0, 0, 1},
		},
		{
			name: "ones",
			want: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		},
	}

	// Enumerate all 2,048 error patterns of weight at most three.
	patterns := [][]int{nil}
	for i := range 23 {
		patterns = append(patterns, []int{i})
		for j := i + 1; j < 23; j++ {
			patterns = append(patterns, []int{i, j})
			for k := j + 1; k < 23; k++ {
				patterns = append(patterns, []int{i, j, k})
			}
		}
	}

	code := golay.New()
	for _, c := range cases {
		encoded := code.Encode(c.want)
		for _, positions := range patterns {
			received := slices.Clone(encoded)
			for _, pos := range positions {
				received[pos] ^= 1
			}

			before := slices.Clone(received)
			if got := code.Decode(received); !slices.Equal(got, c.want) {
				t.Fatalf("%s: errors=%v: Decode() = %v, want %v", c.name, positions, got, c.want)
			}

			if !slices.Equal(received, before) {
				t.Fatalf("%s: errors=%v: Decode mutated input", c.name, positions)
			}
		}
	}
}

func TestEncode_weightDistribution(t *testing.T) {
	cases := []struct {
		weight int
		want   int
	}{
		{
			weight: 0,
			want:   1,
		},
		{
			weight: 7,
			want:   253,
		},
		{
			weight: 8,
			want:   506,
		},
		{
			weight: 11,
			want:   1288,
		},
		{
			weight: 12,
			want:   1288,
		},
		{
			weight: 15,
			want:   506,
		},
		{
			weight: 16,
			want:   253,
		},
		{
			weight: 23,
			want:   1,
		},
	}

	code := golay.New()
	counts := make([]int, code.N()+1)
	for value := range 1 << code.K() {
		data := make([]int, code.K())
		for i := range data {
			data[i] = value >> i & 1
		}

		encoded := code.Encode(data)
		if len(encoded) != code.N() {
			t.Fatalf("data=%v: encoded length = %d, want %d", data, len(encoded), code.N())
		}

		if !slices.Equal(encoded[:code.K()], data) {
			t.Fatalf("data=%v: encoding is not systematic", data)
		}

		if got := code.Syndrome(encoded); !slices.Equal(got, make([]int, code.N()-code.K())) {
			t.Fatalf("data=%v: Syndrome() = %v, want zero", data, got)
		}

		if got := code.Decode(encoded); !slices.Equal(got, data) {
			t.Fatalf("data=%v: Decode() = %v, want %v", data, got, data)
		}

		var weight int
		for _, bit := range encoded {
			weight += bit
		}

		counts[weight]++
	}

	for _, c := range cases {
		if got := counts[c.weight]; got != c.want {
			t.Errorf("weight=%d: count = %d, want %d", c.weight, got, c.want)
		}
	}
}
