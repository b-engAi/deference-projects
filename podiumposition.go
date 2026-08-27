package piscine

func PodiumPosition(podium [][]string) [][]string {
	for i := 0; i < len(podium); i++ {
		if len(podium)-i-1 < i {
			break
		}

		temp := podium[i]
		podium[i] = podium[len(podium)-i-1]

		podium[len(podium)-i-1] = temp

	}
	return podium
}
