package piscine

func Sqrt(nb int) int {
	// 0 and negative numbers have no valid whole square root
	if nb <= 0 {
		return 0
	}

	return findSqrt(nb, 1)
}

func findSqrt(nb int, guess int) int {
	// guess is too large, no whole square root exists
	if guess*guess > nb {
		return 0
	}

	// Perfect whole square root found
	if guess*guess == nb {
		return guess
	}

	return findSqrt(nb, guess+1)
}
