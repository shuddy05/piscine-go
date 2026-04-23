package ztail
package main

import (
	"fmt"
	"os"
)

func atoi(s string) (int, bool) {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

func main() {
	if len(os.Args) < 3 {
		fmt.Printf("Usage: ztail -c <number> <file...>\n")
		os.Exit(1)
	}
	n, ok := atoi(os.Args[2])
	if !ok {
		fmt.Printf("Invalid number: %s\n", os.Args[2])
		os.Exit(1)
	}
	files := os.Args[3:]
	hasError := false
	multiple := len(files) > 1
	first := true
	for _, filename := range files {
		data, err := os.ReadFile(filename)
		if err != nil {
			fmt.Printf("%v\n", err)
			hasError = true
			first = false
			continue
		}
		if multiple {
			if !first {
				fmt.Printf("\n")
			}
			fmt.Printf("==> %s <==\n", filename)
			first = false
		}
		if n >= len(data) {
			fmt.Printf("%s", data)
		} else {
			fmt.Printf("%s", data[len(data)-n:])
		}
	}
	if hasError {
		os.Exit(1)
	}
}