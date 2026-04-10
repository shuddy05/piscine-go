package piscine

import "github.com/01-edu/z01"

func PrintComb() {
	digits := "0123456789"
	for i := 0; i <= 7; i++ {
		for j := i + 1; j <= 8; j++ {
			for k := j + 1; k <= 9; k++ {
				z01.PrintRune([]rune(digits)[i])
				z01.PrintRune([]rune(digits)[j])
				z01.PrintRune([]rune(digits)[k])
				if i != 7 || j != 8 || k != 9 {
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}
			}
		}
	}
	z01.PrintRune('\n')
}
