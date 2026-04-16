package piscine

func AtoiBase(s string, base string) int {
	// Validate base
	if len(base) < 2 {
		return 0
	}

	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			return 0
		}
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return 0
			}
		}
	}

	result := 0
	baseLen := len(base)

	for i := 0; i < len(s); i++ {
		value := -1

		// Find index of s[i] in base
		for j := 0; j < baseLen; j++ {
			if s[i] == base[j] {
				value = j
				break
			}
		}

		// Build number
		result = result*baseLen + value
	}

	return result
}
