package main

import (
	"fmt"
)

func swap(str1, str2 string) (string, string) {
	return str2, str1
}

func naked_return(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return // If you name your variables, you can give a naked return which just returns all of the named variables
}

func main() {
	a, b := swap("hello", "world") // The : infront of the = adopts the type of the return variables, without the need of a var keyword
	fmt.Println(a, b)
	fmt.Println(naked_return(17))
}
