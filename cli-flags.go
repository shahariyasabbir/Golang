package main

import (
	"flag"
	"fmt"
)

func main() {
	// CLI flag define
	name := flag.String("name", "Guest", "Your name")
	age := flag.Int("age", 0, "Your age")

	// Parse flags
	flag.Parse()

	fmt.Printf("👋 Hello %s, you are %d years old.\n", *name, *age)
}
