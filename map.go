package piscine

func Map(f func(int) bool, a []int) []bool {
	rs := make([]bool, len(a))
	for i, v := range a {
		rs[i] = f(v)
	}
	return rs
}
