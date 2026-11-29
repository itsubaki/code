# code

Binary error-correcting codes (Hamming, Golay, LDPC) and the Steane quantum code
in Go. The generic interface `Code[T int | complex128]` shares `N`, `K`, `D`,
`Encode`, and `Decode` across both types. Classical codes implement `Code[int]`
and `LinearCode`; quantum codes implement `Code[complex128]` (also named
`QuantumCode`) with normalized `[]complex128` state vectors.

## Steane code

The `steane` package implements the `[[7,1,3]]` CSS code: one logical qubit in
seven physical qubits, correcting any error acting on a single qubit.

```go
package main

import (
	"fmt"
	"math/cmplx"

	"github.com/itsubaki/code/steane"
)

func main() {
	c := steane.New()
	encoded := c.Encode([]complex128{0.6, 0.8i})

	// Apply an X error on physical qubit 2.
	received := make([]complex128, len(encoded))
	for i, amplitude := range encoded {
		received[i^(1<<2)] = amplitude
	}

	decoded := c.Decode(received)
	fmt.Printf("%.1f %.1f\n", cmplx.Abs(decoded[0]), cmplx.Abs(decoded[1]))
	// 0.6 0.8; the relative phase is also preserved.
}
```
