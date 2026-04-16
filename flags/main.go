package main

import (
	"os"

	"github.com/01-edu/z01"
)

func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}

	// 1. Build the master string
	var r []rune
	for i, arg := range args {
		for _, char := range arg {
			r = append(r, char)
		}
		if i < len(args)-1 {
			r = append(r, ' ')
		}
	}

	// 2. The Hacker's Way: Two-Pointer In-Place Swap
	left, right := 0, len(r)-1

	for left < right {
		// Move left pointer forward until it hits a vowel
		for left < right && !isVowel(r[left]) {
			left++
		}
		// Move right pointer backward until it hits a vowel
		for left < right && !isVowel(r[right]) {
			right--
		}
		// Swap them instantly and move both inward
		if left < right {
			r[left], r[right] = r[right], r[left]
			left++
			right--
		}
	}

	// 3. Print
	for _, char := range r {
		z01.PrintRune(char)
	}
	z01.PrintRune('\n')
}
