# Steane code

The `steane` package implements the `[[7,1,3]]` quantum CSS code using pure
state vectors. It encodes one logical qubit into seven physical qubits and
corrects any error acting on a single physical qubit with ideal syndrome
measurement and recovery.

```go
package main

import (
	"fmt"

	"github.com/itsubaki/code/steane"
)

func main() {
	c := steane.New()
	encoded := c.Encode([]complex128{1, 0})

	// Apply an X error on physical qubit 2.
	received := make([]complex128, len(encoded))
	for i, amplitude := range encoded {
		received[i^(1<<2)] = amplitude
	}

	fmt.Println(c.N(), c.K(), c.D())
	fmt.Println(c.Decode(received))

	// Output:
	// 7 1 3
	// [(1+0i) (0+0i)]
}
```

`Encode` takes two `complex128` amplitudes `[alpha, beta]` representing
`alpha|0⟩ + beta|1⟩` and returns 128 amplitudes. `Decode` takes 128 amplitudes,
measures the stabilizers, applies recovery, and returns two logical amplitudes,
up to an overall phase. Both operations leave their inputs unchanged.
Supply finite, normalized state vectors of the documented lengths; callers
are responsible for these preconditions.

Physical qubit `j` corresponds to bit `j` of a state-vector index, so qubit 0
is the least significant bit. `H()` returns the `3 × 7` binary matrix whose
rows define both the X and Z stabilizers. The logical zero state is the uniform
superposition of the eight binary words in the row span of `H`; logical one
is obtained by flipping all seven bits.

`Measure(state)` returns a six-bit syndrome and the normalized state after
measurement, without modifying the input. The first three bits measure the
Z stabilizers (detecting X errors), and the last three measure the X stabilizers
(detecting Z errors). A syndrome bit is `0` for eigenvalue `+1` and `1` for
eigenvalue `-1`. Outcomes are sampled according to their probabilities.
Errors on multiple physical qubits are outside the correction guarantee.
