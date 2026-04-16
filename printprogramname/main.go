package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	name := os.Args[0]

	lastSlash := -1
	for i := 0; i < len(name); i++ {
		if name[i] == '/' {
			lastSlash = i
		}
	}

	// Use range to correctly handle runes
	for _, ch := range name[lastSlash+1:] {
		z01.PrintRune(ch)
	}

	z01.PrintRune('\n')
}
