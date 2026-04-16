package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		help()
		return
	}

	var insert, str string
	var order bool

	// Single-pass parsing: evaluate everything in one go
	for _, arg := range os.Args[1:] {
		if arg == "-h" || arg == "--help" {
			help()
			return
		} else if arg == "-o" || arg == "--order" {
			order = true
		} else if len(arg) >= 9 && arg[:9] == "--insert=" {
			insert = arg[9:]
		} else if len(arg) >= 3 && arg[:3] == "-i=" {
			insert = arg[3:]
		} else {
			str = arg
		}
	}

	r := []rune(str + insert)

	if order {
		for i := 0; i < len(r); i++ {
			for j := i + 1; j < len(r); j++ {
				if r[i] > r[j] {
					r[i], r[j] = r[j], r[i]
				}
			}
		}
	}

	fmt.Println(string(r))
}

func help() {
	// A single, memory-efficient print statement using escape characters
	fmt.Print("--insert\n  -i\n\t This flag inserts the string into the string passed as argument.\n--order\n  -o\n\t This flag will behave like a boolean, if it is called it will order the argument.\n")
}
