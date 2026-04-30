package main

import (
	"fmt"
	"os"
	"strings"

	"ascii-art/ascii"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <text>")
		return
	}

	input := os.Args[1]

	if input == "" {
		return
	}

	input = strings.ReplaceAll(input, `\n`, "\n")

	chars, err := ascii.Load("banner/standard.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	output := ascii.Render(chars, input)
	fmt.Print(output)
}