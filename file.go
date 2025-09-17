package main

import (
	"fmt"
	"os"
)

func main() {
	// 1. Write to file
	content := "This is written in Golang!\n"
	err := os.WriteFile("sample.txt", []byte(content), 0644)
	if err != nil {
		panic(err)
	}
	fmt.Println("✅ sample.txt file created.")

	// 2. Read from file
	data, err := os.ReadFile("sample.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println("📖 File content:", string(data))
}
