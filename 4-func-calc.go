package main

import (
	"fmt"
)

func add(num1 int, num2 int) int {
	return num1 + num2
}

func subtract(num1, num2 int) int {
	return num1 - num2
}

func main() {
	fmt.Println(add(5, 10))
	fmt.Println(subtract(5, 10))
}
