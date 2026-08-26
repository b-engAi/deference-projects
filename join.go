package piscine

func Join(strs []string, sep string) string {
	rs := ""
	for i, r := range strs {

		if i != 0 {
			rs += sep
		}
		rs += r

	}
	return rs
}
