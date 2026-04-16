package piscine

func Compare(a, b string) int {
	aRunes := []rune(a)
	bRunes := []rune(b)

	aLen := len(aRunes)
	bLen := len(bRunes)

	min := aLen
	if bLen < min {
		min = bLen
	}

	for i := 0; i < min; i++ {
		if aRunes[i] < bRunes[i] {
			return -1
		} else if aRunes[i] > bRunes[i] {
			return 1
		}
	}

	if aLen < bLen {
		return -1
	} else if aLen > bLen {
		return 1
	}
	return 0
}
