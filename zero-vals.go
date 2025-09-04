package main

import "fmt"

func main() {
	var i int                               // unassigned = 0
	var f float64                           // unassigned = 0
	var b bool                              // unassigned = false
	var s string                            // unassigned = ""
	fmt.Printf("%v %v %v %q\n", i, f, b, s) // %v formats as an int, %q formats as a string with "" around it
}
