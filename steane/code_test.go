package steane_test

import (
	"fmt"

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
	fmt.Println(decoded)

	// Output:
	// 7 1 3
	// [(1+0i) (0+0i)]
}
