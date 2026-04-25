package piscine

func LoafOfBread(str string) string {
	result := ""
	word := ""
	count := 0

	// count non-space characters
	total := 0
	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			total++
		}
	}

	if total < 5 {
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

			// skip next NON-SPACE character
			i++
			for i < len(str) && str[i] == ' ' {
				i++
			}
			i++
			continue
		}

		i++
	}

	return result + "\n"
}
