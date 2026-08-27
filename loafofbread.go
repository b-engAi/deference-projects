package piscine

func LoafOfBread(str string) string {
	if str == "" {
		return "\n"
	}

	if len(str) < 5 {
		return "Invalid Output\n"
	}

	result := ""
	count := 0
	i := 0

	for i < len(str) {
		if str[i] == ' ' {
			i++
			continue
		}

		result += string(str[i])
		count++
		i++

		if count == 5 {
			count = 0

			if i < len(str) {
				i++
			}
			j := i
			for j < len(str) && str[j] == ' ' {
				j++
			}

			if j < len(str) {
				result += " "
			}
		}
	}

	return result + "\n"
}
