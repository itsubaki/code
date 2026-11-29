# LDPC code

The `ldpc` package constructs a binary linear code from a supplied sparse
parity-check matrix. It derives a generator matrix by elimination over GF(2)
and decodes using iterative hard-decision bit flipping.

```go
package main

import (
	"fmt"

	"github.com/itsubaki/code/ldpc"
)

func main() {
	c := ldpc.New([][]int{
		{1, 1, 1, 0, 0, 0},
		{1, 0, 0, 1, 1, 0},
		{0, 1, 0, 1, 0, 1},
		{0, 0, 1, 0, 1, 1},
	})

	encoded := c.Encode([]int{1, 0, 1})
	encoded[0] ^= 1
	data, ok := c.DecodeWithStatus(encoded)

	fmt.Println(c.N(), c.K(), c.D())
	fmt.Println(data, ok)

	// Output:
	// 6 3 -1
	// [1 0 1] true
}
```
