package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	var queens [8]int
	var solve func(col int)
	solve = func(col int) {
		if col == 8 {
			for _, row := range queens {
				z01.PrintRune(rune('0' + row + 1))
			}
			z01.PrintRune('\n')
			return
		}
		for row := 0; row < 8; row++ {
			safe := true
			for c := 0; c < col; c++ {
				r := queens[c]
				if r == row || r-c == row-col || r+c == row+col {
					safe = false
					break
				}
			}
			if safe {
				queens[col] = row
				solve(col + 1)
			}
		}
	}
	solve(0)
}
