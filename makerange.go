package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	numb := make([]int, max-min)
	for i := min; i < max; i++ {
		numb[i-min] = i
	}
	return numb
}
