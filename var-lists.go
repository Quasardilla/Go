package main

import "fmt"

var java, python, c bool // Needs a type declaration because vars aren't set

func main() {
	var i int
	var num, num1, str = 4, 100, "help me" // Doesn't need a type declaration because the values are set
	fmt.Println(i, java, python, c)
	fmt.Println(num, num1, str)
}
