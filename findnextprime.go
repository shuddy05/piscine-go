package piscine

func FindNextPrime(nb int) int {
	// Handle numbers less than 2, first prime is 2
	if nb <= 2 {
		return 2
	}

	// If nb itself is prime, return it
	if IsPrime(nb) {
		return nb
	}

	// If even, jump to next odd number to skip even checks
	if nb%2 == 0 {
		nb++
	}

	return findPrime(nb)
}

func findPrime(nb int) int {
	if IsPrime(nb) {
		return nb
	}
	// Step by 2 to skip even numbers entirely
	return findPrime(nb + 2)
}
