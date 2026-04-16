package sortparams
package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	// Bubble sort
	for i := 0; i < len(args)-1; i++ {
		for j := 0; j < len(args)-i-1; j++ {
			if compare(args[j], args[j+1]) > 0 {
				args[j], args[j+1] = args[j+1], args[j]
			}
		}
	}

	// Print result
	for _, arg := range args {
		for _, ch := range arg {
			z01.PrintRune(ch)
		}
		z01.PrintRune('\n')
	}
}

// compare returns >0 if s1 > s2
func compare(s1, s2 string) int {
	i := 0

	for i < len(s1) && i < len(s2) {
		if s1[i] != s2[i] {
			return int(s1[i]) - int(s2[i])
		}
		i++
	}

	return len(s1) - len(s2)
}