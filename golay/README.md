# Golay code

The `golay` package implements the binary `(23,12,7)` Golay code.
It encodes 12 data bits into 23 bits and corrects any combination of up to
three bit errors using a precomputed syndrome lookup table.

```go
package main

import (
	"fmt"

	"github.com/itsubaki/code/golay"
)

func main() {
	c := golay.New()
	data := []int{
		1, 0, 1, 1,
		0, 0, 1, 0,
		1, 0, 0, 1,
	}

	encoded := c.Encode(data)
	encoded[0] ^= 1
	encoded[10] ^= 1
	encoded[22] ^= 1
	fmt.Println(c.Decode(encoded))

	// Output: [1 0 1 1 0 0 1 0 1 0 0 1]
}
```
