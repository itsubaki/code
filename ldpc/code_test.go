package ldpc_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/itsubaki/code/ldpc"
)

func parity() [][]int {
	return [][]int{
		{1, 1, 1, 0, 0, 0},
		{1, 0, 0, 1, 1, 0},
		{0, 1, 0, 1, 0, 1},
		{0, 0, 1, 0, 1, 1},
	}
}

func Example() {
	c := ldpc.New(parity())
	encoded := c.Encode([]int{1, 0, 1})
	encoded[0] ^= 1
	data, ok := c.DecodeWithStatus(encoded)

	fmt.Println(c.N(), c.K(), c.D())
	fmt.Println(data, ok)
	// Output:
	// 6 3 -1
	// [1 0 1] true
}

func Test_nullspace(t *testing.T) {
	for _, h := range [][][]int{
		parity(),
		{{0, 1, 1, 0}, {0, 0, 1, 1}, {0, 1, 0, 1}},
		{{0, 0, 0}},
		{{1, 0}, {0, 1}},
	} {
		c := ldpc.New(h)

		words := make(map[string]bool)
		for value := range 1 << c.K() {
			data := make([]int, c.K())
			for i := range data {
				data[i] = value >> i & 1
			}

			word := c.Encode(data)
			words[fmt.Sprint(word)] = true
			if got := c.Decode(word); !slices.Equal(got, data) {
				t.Fatalf("round trip: got %v, want %v", got, data)
			}
		}

		if len(words) != 1<<c.K() {
			t.Fatal("generator is not injective")
		}

		for value := range 1 << c.N() {
			word := make([]int, c.N())
			for j := range word {
				word[j] = value >> j & 1
			}

			valid := true
			for _, row := range h {
				var s int
				for j, bit := range row {
					s ^= bit & word[j]
				}
				valid = valid && s == 0
			}

			if words[fmt.Sprint(word)] != valid {
				t.Fatalf("kernel mismatch for H=%v, word=%v", h, word)
			}
		}
	}
}
