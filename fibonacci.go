package piscine

func Fibonacci(index int) int {
	// Return -1 for negative index
	if index < 0 {
		return -1
	}

	// Base cases: F(0) = 0, F(1) = 1
	if index == 0 {
		return 0
	}
	if index == 1 {
		return 1
	}

	return Fibonacci(index-1) + Fibonacci(index-2)
}
