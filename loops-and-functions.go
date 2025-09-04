package main

import (
	"fmt"
)

func Sqrt(x float64) float64 {
	z := 1.0
	zprev := z
	for i := 0; i < 10 || z-zprev < 0.000001; i++ {
		zprev = z
		z -= (z*z - x) / (2 * z)
		fmt.Println(z)
	}

	return z
}

func main() {
	fmt.Println(Sqrt(875421))
}
