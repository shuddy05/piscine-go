package piscine

import "github.com/01-edu/z01"

var first = true

func PrintCombN(n int) {
	first = true
	arr := make([]rune, n)
	generate(arr, 0, n, '0')
}

func generate(arr []rune, index int, n int, start rune) {
	if index == n {
		if !first {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
		first = false

		for i := 0; i < n; i++ {
			z01.PrintRune(arr[i])
		}
		return
	}

	for c := start; c <= '9'; c++ {
		arr[index] = c
		generate(arr, index+1, n, c+1)
	}
}
