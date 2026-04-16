package main

import (
	"os"

	"github.com/01-edu/z01"
)

func isNumber(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

func atoi(s string) int {
	n := 0
	for _, ch := range s {
		n = n*10 + int(ch-'0')
	}
	return n
}

func main() {
	args := os.Args[1:]
	upper := false
	start := 0

	if len(args) > 0 && args[0] == "--upper" {
		upper = true
		start = 1
	}

	// IMPORTANT: if no args → print nothing
	if len(args) == 0 || (len(args) == 1 && upper) {
		return
	}

	for i := start; i < len(args); i++ {
		if !isNumber(args[i]) {
			z01.PrintRune(' ')
			continue
		}

		n := atoi(args[i])

		if n < 1 || n > 26 {
			z01.PrintRune(' ')
			continue
		}

		char := rune('a' + n - 1)

		if upper {
			char = char - 32
		}

		z01.PrintRune(char)
	}
}
