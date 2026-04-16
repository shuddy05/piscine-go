package flags
package main

import (
	"os"

	"github.com/01-edu/z01"
)

// HELP TEXT
func printHelp() {
	help := []string{
		"--insert",
		"  -i",
		"         This flag inserts the string into the string passed as argument.",
		"--order",
		"  -o",
		"         This flag will behave like a boolean, if it is called it will order the argument.",
	}

	for _, line := range help {
		for _, ch := range line {
			z01.PrintRune(ch)
		}
		z01.PrintRune('\n')
	}
}

// SORT STRING (ASCII)
func sortString(s string) string {
	r := []rune(s)

	for i := 0; i < len(r)-1; i++ {
		for j := 0; j < len(r)-i-1; j++ {
			if r[j] > r[j+1] {
				r[j], r[j+1] = r[j+1], r[j]
			}
		}
	}

	return string(r)
}

// EXTRACT VALUE FROM --insert=xxxx
func getInsert(arg string) string {
	for i := 0; i < len(arg); i++ {
		if arg[i] == '=' {
			return arg[i+1:]
		}
	}
	return ""
}

func main() {
	args := os.Args[1:]

	// HELP CASE
	if len(args) == 0 || contains(args, "--help") || contains(args, "-h") {
		printHelp()
		return
	}

	var insert string
	order := false
	var base string

	// PARSE ARGS
	for _, arg := range args {
		if arg == "--order" || arg == "-o" {
			order = true
		} else if len(arg) >= 9 && arg[:9] == "--insert=" {
			insert = getInsert(arg)
		} else if len(arg) >= 3 && arg[:3] == "-i=" {
			insert = getInsert(arg)
		} else {
			base = arg
		}
	}

	// APPLY INSERT
	result := base + insert

	// APPLY ORDER
	if order {
		result = sortString(result)
	}

	// PRINT RESULT
	for _, ch := range result {
		z01.PrintRune(ch)
	}
	z01.PrintRune('\n')
}

// CHECK FUNCTION
func contains(args []string, target string) bool {
	for _, a := range args {
		if a == target {
			return true
		}
	}
	return false
}