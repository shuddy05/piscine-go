package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	word := ""

	// We loop through every character
	for i := 0; i < len(str); i++ {
		char := str[i]

		if char != ' ' {
			// If it's not a space, build the word
			word += string(char)
		} else {
			// If it IS a space, save the current word (even if empty)
			summary[word]++
			word = "" // Start a fresh word
		}
	}

	// ALWAYS save the word we were working on when the loop ends
	summary[word]++

	return summary
}
