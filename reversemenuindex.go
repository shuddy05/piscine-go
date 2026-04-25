package piscine

func ReverseMenuIndex(menu []string) []string {
	result := make([]string, len(menu))

	for i, v := range menu {
		result[len(menu)-1-i] = v
	}

	return result
}
