package piscine

func Abort(a, b, c, d, e int) int {
	numb := []int{a, b, c, d, e}

	for i := 0; i < len(numb)-1; i++ {
		swap := false
		for j := 0; j < len(numb)-1; j++ {
			if numb[j] > numb[j+1] {
				swap = true
				temp := numb[j]
				numb[j] = numb[j+1]
				numb[j+1] = temp

			}
		}
		if !swap {
			break
		}
	}
	return numb[2]
}
