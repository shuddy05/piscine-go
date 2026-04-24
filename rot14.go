package piscine

func Rot14(s string) string {
	result := []rune{}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			result = append(result, 'a'+(r-'a'+14)%26)
		case r >= 'A' && r <= 'Z':
			result = append(result, 'A'+(r-'A'+14)%26)
		default:
			result = append(result, r)
		}
	}
	return string(result)
}
