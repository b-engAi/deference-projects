package piscine

func StringToIntSlice(str string) []int {
	var rs []int
	for _, r := range str {
		rs = append(rs, int(r))
	}
	return rs
}
