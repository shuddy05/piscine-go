package piscine

func IsPrime(nb int) bool {
	// 1 and below are not prime
	if nb <= 1 {
		return false
	}

	// 2 and 3 are prime
	if nb <= 3 {
		return true
	}

	// Eliminate multiples of 2 and 3 early
	if nb%2 == 0 || nb%3 == 0 {
		return false
	}

	return checkDivisor(nb, 5)
}

func checkDivisor(nb int, divisor int) bool {
	// Optimization: only check up to square root of nb
	if divisor*divisor > nb {
		return true
	}

	if nb%divisor == 0 || nb%(divisor+2) == 0 {
		return false
	}

	return checkDivisor(nb, divisor+6)
}
