package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	args := os.Args[1:]
	upper := false

	if len(args) > 0 && args[0] == "--upper" {
		upper = true
		args = args[1:]
	}

	var result strings.Builder

	for _, arg := range args {
		n, err := strconv.Atoi(arg)
		if err != nil || n < 1 || n > 26 {
			result.WriteByte(' ')
		} else {
			ch := byte('a' + n - 1)
			if upper {
				ch = byte('A' + n - 1)
			}
			result.WriteByte(ch)
		}
	}

	fmt.Println(result.String())
}
