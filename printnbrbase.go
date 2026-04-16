package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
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

	b := len(base)

	if nbr < 0 {
		z01.PrintRune('-')
		// avoid overflow by working with negative remainders
		if nbr/b != 0 {
			PrintNbrBase(nbr/b, base)
		}
		z01.PrintRune(rune(base[-(nbr % b)]))
		return
	}

	if nbr/b != 0 {
		PrintNbrBase(nbr/b, base)
	}
	z01.PrintRune(rune(base[nbr%b]))
}
