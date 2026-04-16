package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	// Validate base
	if len(base) < 2 {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}
	seen := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || seen[r] {
			z01.PrintRune('N')
			z01.PrintRune('V')
			return
		}
		seen[r] = true
	}

	// Handle negative
	if nbr < 0 {
		z01.PrintRune('-')
		nbr = -nbr
	}

	// Convert and print
	b := len(base)
	if nbr < b {
		z01.PrintRune(rune(base[nbr]))
		return
	}
	PrintNbrBase(nbr/b, base)
	z01.PrintRune(rune(base[nbr%b]))
}
