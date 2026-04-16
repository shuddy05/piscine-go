package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	name := os.Args[0]

	// Find last '/' and cut everything before it
	lastSlash := -1
	for i := 0; i < len(name); i++ {
		if name[i] == '/' {
			lastSlash = i
		}
	}

	// Print only the name after the last '/'
	for i := lastSlash + 1; i < len(name); i++ {
		z01.PrintRune(rune(name[i]))
	}

	z01.PrintRune('\n')
}
