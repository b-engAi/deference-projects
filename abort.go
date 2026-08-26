package piscine

func Abort(a, b, c, d, e int) int {
	numb := []int{a, b, c, d, e}

	for i := 0; i < len(numb); i++ {
		for j := i + 1; j < len(numb); j++ {
			if numb[i] > numb[j] {
				temp := numb[j]
				numb[i] = numb[j]
				numb[j] = temp

			}
		}
	}
	return numb[len(numb)/2]
}
