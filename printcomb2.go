package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	digits := "0123456789"
	for i := 0; i <= 98; i++ {
		for j := i + 1; j <= 99; j++ {
			z01.PrintRune([]rune(digits)[i/10])
			z01.PrintRune([]rune(digits)[i%10])
			z01.PrintRune(' ')
			z01.PrintRune([]rune(digits)[j/10])
			z01.PrintRune([]rune(digits)[j%10])
			if i != 98 || j != 99 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}
