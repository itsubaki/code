package hamming_test

import (
	"fmt"

	"github.com/itsubaki/code/hamming"
	"github.com/itsubaki/code/matrix"
)

func Example() {
	H := [][]int{
		{0, 0, 0, 1, 1, 1, 1},
		{0, 1, 1, 0, 0, 1, 1},
		{1, 0, 1, 0, 1, 0, 1},
	}

	G := [][]int{
		{1, 0, 0, 0, 0, 1, 1},
		{0, 1, 0, 0, 1, 0, 1},
		{0, 0, 1, 0, 1, 1, 0},
		{0, 0, 0, 1, 1, 1, 1},
	}

	GHT := matrix.MatMul(G, matrix.Transpose(H))
	fmt.Println(matrix.IsZero(GHT))

	// Output:
	// true
}

func ExampleNew() {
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
