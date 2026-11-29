package steane_test

import (
	"fmt"
	"math/cmplx"

	"github.com/itsubaki/code/steane"
)

func Example() {
	c := steane.New()
	encoded := c.Encode([]complex128{1, 0})

	// An X error on physical qubit 2 permutes state-vector indices.
	received := make([]complex128, len(encoded))
	for i, amplitude := range encoded {
		received[i^(1<<2)] = amplitude
	}

	decoded := c.Decode(received)
	fmt.Println(c.N(), c.K(), c.D())
	fmt.Printf("%.3f %.3f\n", cmplx.Abs(decoded[0]), cmplx.Abs(decoded[1]))

	// Output:
	// 7 1 3
	// 1.000 0.000
}
