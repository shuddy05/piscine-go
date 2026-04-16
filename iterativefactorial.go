package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 {
		return 0
	}
	result := 1
	for i := 2; i <= nb; i++ {
		prev := result
		result *= i
		if result/i != prev {
			return 0
		}
	}
	return result
}
