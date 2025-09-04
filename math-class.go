package main

import (
	"fmt"
	"math/rand"
)

func randomNum() {
	fmt.Println("Hello! Here's a random number: ", rand.Intn(10))
}

func main() {
	randomNum()
}
