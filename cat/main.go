package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		io.Copy(os.Stdout, os.Stdin)
		return
	}

	for _, filename := range args {
		content, err := os.ReadFile(filename)
		if err != nil {
			printStr("ERROR: open " + filename + ": no such file or directory\n")
			os.Exit(1)
		}
		printStr(string(content))
	}
}
