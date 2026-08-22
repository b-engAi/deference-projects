package piscine

func AppendRange(min, max int) []int {
	if min >= max {
		return nil
	}
	var numb []int
	for i := min; i < max; i++ {
		numb = append(numb, i)
	}
	return numb
}
