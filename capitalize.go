package piscine

func Capitalize(s string) string {
	result := ""
	newWord := true

	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			if newWord && r >= 'a' && r <= 'z' {
				r -= 32
			} else if !newWord && r >= 'A' && r <= 'Z' {
				r += 32
			}
			newWord = false
		} else {
			newWord = true
		}
		result += string(r)
	}

	return result
}
