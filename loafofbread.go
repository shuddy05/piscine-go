package piscine

func LoafOfBread(str string) string {
	count := 0

	for _, r := range str {
		if r != ' ' {
			count++
		}
	}

	if count == 0 {
		return "\n"
	}

	if count < 5 {
		return "Invalid Output\n"
	}

	result := ""
	word := ""
	letters := 0
	i := 0

	for i < len(str) {
		if str[i] != ' ' {
			word += string(str[i])
			letters++
		}

		if letters == 5 {
			if result != "" {
				result += " "
			}
			result += word
			word = ""
			letters = 0
			i++
		}

		i++
	}

	if word != "" {
		if result != "" {
			result += " "
		}
		result += word
	}

	return result + "\n"
}
