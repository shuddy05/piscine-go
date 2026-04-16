package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	// validate base
	if len(base) < 2 {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}
	for i, r := range base {
		if r == '+' || r == '-' {
			z01.PrintRune('N')
			z01.PrintRune('V')
			return
		}
		for j, r2 := range base {
			if i != j && r == r2 {
				z01.PrintRune('N')
				z01.PrintRune('V')
				return
			}
		}
	}

	// handle negative
	if nbr < 0 {
		z01.PrintRune('-')
	}

	baseLen := len(base)
	var digits [64]rune
	count := 0

	// use negative arithmetic throughout to avoid overflow
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	for nbr != 0 {
		rem := nbr % baseLen
		if rem > 0 {
			rem = -rem
		}
		digits[count] = rune(base[-rem])
		count++
		nbr /= baseLen
	}

	// print in reverse
	for i := count - 1; i >= 0; i-- {
		z01.PrintRune(digits[i])
	}
}
