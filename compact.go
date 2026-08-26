package piscine

func Compact(ptr *[]string) int {
	i := 0
	for _, v := range *ptr {
		if v != "" {
			(*ptr)[i] = v
			i++
		}
	}
	*ptr = (*ptr)[:i]
	return i
}
