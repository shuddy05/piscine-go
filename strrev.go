package piscine

func StrRev(s string) string {
	runes := []rune(s)
	result := []rune{}
	for i := len(runes) - 1; i >= 0; i-- {
		result = append(result, runes[i])
	}
	return string(result)
}
