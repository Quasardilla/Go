package main

import (
	"fmt"
	"math/cmplx"
)

var ( //Allows you to specifically declare types while also assigning values
	ToBe   bool       = false
	MaxInt uint64     = 1<<64 - 1
	z      complex128 = cmplx.Sqrt(-5 + 12i)
)

// var ToBe, MaxInt, z = false, 1<<64 - 1, cmplx.Sqrt(-5 + 12i) // Shortened code for the above

func main() {
	fmt.Printf("Type: %T Value: %v\n", ToBe, ToBe)
	fmt.Printf("Type: %T Value: %v\n", MaxInt, MaxInt)
	fmt.Printf("Type: %T Value: %v\n", z, z)
}
