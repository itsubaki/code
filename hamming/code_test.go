package hamming_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/itsubaki/code/hamming"
	"github.com/itsubaki/code/matrix"
)

func Example() {
	code := hamming.New(7, 4)
	G, H := code.G(), code.H()

	for _, row := range G {
		fmt.Println(row)
	}
	fmt.Println(".")

	for _, row := range H {
		fmt.Println(row)
	}
	fmt.Println(".")

	GHT := matrix.MatMul(G, matrix.Transpose(H))
	fmt.Println(matrix.IsZero(GHT))

	// Output:
	// [1 0 0 0 1 1 0]
	// [0 1 0 0 1 0 1]
	// [0 0 1 0 0 1 1]
	// [0 0 0 1 1 1 1]
	// .
	// [1 1 0 1 1 0 0]
	// [1 0 1 1 0 1 0]
	// [0 1 1 1 0 0 1]
	// .
	// true
}

func TestNew(t *testing.T) {
	cases := []struct {
		name string
		n    int
		k    int
		want int
	}{
		{
			name: "hamming7",
			n:    7,
			k:    4,
			want: 3,
		},
		{
			name: "hamming15",
			n:    15,
			k:    11,
			want: 3,
		},
		{
			name: "hamming31",
			n:    31,
			k:    26,
			want: 3,
		},
	}

	for _, c := range cases {
		code := hamming.New(c.n, c.k)
		if code.N() != c.n || code.K() != c.k || code.D() != c.want {
			t.Errorf("%s: parameters = (%d,%d,%d), want (%d,%d,%d)", c.name, code.N(), code.K(), code.D(), c.n, c.k, c.want)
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
			data: []int{0, 0, 0, 0},
			want: []int{0, 0, 0, 0, 0, 0, 0},
		},
		{
			name: "firstBit",
			data: []int{1, 0, 0, 0},
			want: []int{1, 0, 0, 0, 1, 1, 0},
		},
		{
			name: "mixed",
			data: []int{1, 0, 1, 0},
			want: []int{1, 0, 1, 0, 1, 0, 1},
		},
		{
			name: "ones",
			data: []int{1, 1, 1, 1},
			want: []int{1, 1, 1, 1, 1, 1, 1},
		},
	}

	code := hamming.New(7, 4)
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
			encoded: []int{1, 0, 1, 0, 1, 0, 1},
			want:    []int{0, 0, 0},
		},
		{
			name:    "dataError",
			encoded: []int{0, 0, 1, 0, 1, 0, 1},
			want:    []int{1, 1, 0},
		},
		{
			name:    "parityError",
			encoded: []int{1, 0, 1, 0, 1, 0, 0},
			want:    []int{0, 0, 1},
		},
	}

	code := hamming.New(7, 4)
	for _, c := range cases {
		if got := code.Syndrome(c.encoded); !slices.Equal(got, c.want) {
			t.Errorf("%s: Syndrome() = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestDecode(t *testing.T) {
	cases := []struct {
		name string
		n    int
		k    int
	}{
		{
			name: "hamming7",
			n:    7,
			k:    4,
		},
		{
			name: "hamming15",
			n:    15,
			k:    11,
		},
	}

	for _, c := range cases {
		code := hamming.New(c.n, c.k)
		for value := range 1 << c.k {
			want := make([]int, c.k)
			for i := range want {
				want[i] = value >> i & 1
			}

			encoded := code.Encode(want)
			for pos := -1; pos < c.n; pos++ {
				received := slices.Clone(encoded)
				if pos >= 0 {
					received[pos] ^= 1
				}
				before := slices.Clone(received)

				if got := code.Decode(received); !slices.Equal(got, want) {
					t.Fatalf("%s: data=%v, error=%d: Decode() = %v, want %v", c.name, want, pos, got, want)
				}

				if !slices.Equal(received, before) {
					t.Fatalf("%s: Decode mutated input", c.name)
				}
			}
		}
	}
}
