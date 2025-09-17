package main

import "fmt"

func main() {
	// For loop
	fmt.Println("🔁 Printing numbers 1 to 5:")
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	// If-else example
	num := 7
	if num%2 == 0 {
		fmt.Println(num, "is Even")
	} else {
		fmt.Println(num, "is Odd")
	}
}
