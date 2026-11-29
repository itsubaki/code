package golay_test

import (
	"fmt"

	"github.com/itsubaki/code/golay"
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
