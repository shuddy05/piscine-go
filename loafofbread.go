package piscine

func LoafOfBread(str string) string {
	result := ""
	count := 0
	total := 0

	// count non-space characters
	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			total++
		}
	}

	if total < 5 {
		return "Invalid Output\n"
	}

	skip := false

	for i := 0; i < len(str); i++ {
		if skip {
			if str[i] != ' ' {
				skip = false
				continue
			}
		}

		if str[i] != ' ' {
			count++
		}

		result += string(str[i])

		if count == 5 {
			count = 0
			skip = true
		}
	}

	return result + "\n"
}
