package piscine

func LoafOfBread(str string) string {
	count := 0
	result := ""
	word := ""
	totalChars := 0

	// Count non-space characters first
	for _, c := range str {
		if c != ' ' {
			totalChars++
		}
	}

	if totalChars < 5 {
		return "Invalid Output\n"
	}

	i := 0
	for i < len(str) {
		if str[i] != ' ' {
			word += string(str[i])
			count++
		}

		if count == 5 {
			result += word
			word = ""
			count = 0
			i++ // skip next character
		}

		i++
	}

	return result + "\n"
}
