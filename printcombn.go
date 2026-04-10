package piscine

import "github.com/01-edu/z01"

func printCombs(digits string, combo []int, start int, n int, first *bool) {
	if len(combo) == n {
		if !*first {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
		*first = false
		for _, d := range combo {
			z01.PrintRune([]rune(digits)[d])
		}
		return
	}
	for i := start; i <= 9-(n-len(combo))+1; i++ {
		combo = append(combo, i)
		printCombs(digits, combo, i+1, n, first)
		combo = combo[:len(combo)-1]
	}
}

func PrintCombN(n int) {
	digits := "0123456789"
	first := true
	printCombs(digits, []int{}, 0, n, &first)
	z01.PrintRune('\n')
}
