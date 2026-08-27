package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}
	drct := f(a[0], a[1])
	for i := 1; i < len(a)-1; i++ {
		curr := f(a[i], a[i+1])

		if drct > 0 && curr < 0 {
			return false
		}
		if drct < 0 && curr > 0 {
			return false
		}

	}
	return true
}
