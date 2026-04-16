package piscine

func Index(s, toFind string) int {
	sRunes := []rune(s)
	fRunes := []rune(toFind)

	sLen := len(sRunes)
	fLen := len(fRunes)

	if fLen == 0 {
		return 0
	}
	if fLen > sLen {
		return -1
	}

	for i := 0; i <= sLen-fLen; i++ {
		match := true
		for j := 0; j < fLen; j++ {
			if sRunes[i+j] != fRunes[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
