package piscine

func RecursiveFactorial(nb int) int {
	// Return 0 for negative numbers or values too large (overflow prevention)
	if nb < 0 || nb > 20 {
		return 0
	}

	// Base case: 0! = 1
	if nb == 0 {
		return 1
	}

	return nb * RecursiveFactorial(nb-1)
}
