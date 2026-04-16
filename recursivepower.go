package piscine

func RecursivePower(nb int, power int) int {
	// Return 0 for negative powers
	if power < 0 {
		return 0
	}

	// Base case: any number to the power of 0 is 1
	if power == 0 {
		return 1
	}

	return nb * RecursivePower(nb, power-1)
}
