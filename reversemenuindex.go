package piscine

func ReverseMenuIndex(menu []string) []string {
	var rs []string
	for i := len(menu) - 1; i >= 0; i-- {
		rs = append(rs, menu[i])
	}
	return rs
}
