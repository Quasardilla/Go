package main

import "fmt"

func main() {
	sum := 0
	for i := 0; i < 10; i++ { //The classic for loop
		sum += i
	}
	fmt.Println(sum)

	for sum < 1000 { // A go while loop
		sum += sum
		if sum%100 < 50 {
			fmt.Println("wha") // curly braces required after if statement

		}
	}

	// for { // Infinite Loop

	// }
}
