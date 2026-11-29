# Hamming code

The `hamming` package implements binary Hamming codes with parameters
`(n, k, 3)`, where `n = 2^m - 1` and `k = n - m` for `m >= 2`.
Examples include `(7,4,3)`, `(15,11,3)`, and `(31,26,3)`.
Each code corrects any single-bit error.

```go
package main

import (
	"fmt"

	"github.com/itsubaki/code/hamming"
)

func main() {
	c := hamming.New(7, 4)

	encoded := c.Encode([]int{1, 0, 1, 0})
	encoded[2] ^= 1
	fmt.Println(c.Decode(encoded))

	// Output: [1 0 1 0]
}
```
