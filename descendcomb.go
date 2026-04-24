package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	first := true
	for i := 99; i >= 1; i-- {
		for j := i - 1; j >= 0; j-- {
			if !first {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			first = false
			// print i as two digits
			z01.PrintRune(rune('0' + i/10))
			z01.PrintRune(rune('0' + i%10))
			z01.PrintRune(' ')
			// print j as two digits
			z01.PrintRune(rune('0' + j/10))
			z01.PrintRune(rune('0' + j%10))
		}
	}
	z01.PrintRune('\n')
}
