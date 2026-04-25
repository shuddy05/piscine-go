package piscine

func PodiumPosition(podium [][]string) [][]string {
	result := make([][]string, len(podium))

	for i, v := range podium {
		result[len(podium)-1-i] = v
	}

	return result
}
