package piscine

func DescendAppendRange(max, min int) []int {
	if min >= max {
		return []int{}
	}
	var rs []int
	for i := max; i > min; i-- {
		rs = append(rs, i)
	}
	return rs
}
