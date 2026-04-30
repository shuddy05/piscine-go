package main

import "os"

func atoi(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, false
	}
	n := int64(0)
	neg := false
	i := 0
	if s[0] == '-' {
		neg = true
		i = 1
	}
	if i == len(s) {
		return 0, false
	}
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	if neg {
		n = -n
	}
	return n, true
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	result := ""
	for n > 0 {
		result = string(rune('0'+n%10)) + result
		n /= 10
	}
	if neg {
		result = "-" + result
	}
	return result
}

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, ok1 := atoi(os.Args[1])
	op := os.Args[2]
	b, ok2 := atoi(os.Args[3])

	if !ok1 || !ok2 {
		return
	}

	switch op {
	case "+":
		result := a + b
		if (b > 0 && result < a) || (b < 0 && result > a) {
			return
		}
		os.Stdout.WriteString(itoa(result) + "\n")
	case "-":
		result := a - b
		if (b > 0 && result > a) || (b < 0 && result < a) {
			return
		}
		os.Stdout.WriteString(itoa(result) + "\n")
	case "*":
		if b != 0 && (a*b)/b != a {
			return
		}
		os.Stdout.WriteString(itoa(a*b) + "\n")
	case "/":
		if b == 0 {
			os.Stdout.WriteString("No division by 0\n")
			return
		}
		os.Stdout.WriteString(itoa(a/b) + "\n")
	case "%":
		if b == 0 {
			os.Stdout.WriteString("No modulo by 0\n")
			return
		}
		os.Stdout.WriteString(itoa(a%b) + "\n")
	default:
		return
	}
}
