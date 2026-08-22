package piscine

func SplitWhiteSpaces(s string) []string {
	var rs []string
	part := ""
	for _, arg := range s {
		if arg == ' ' || arg == '\t' || arg == '\n' {
			if part != "" {
				rs = append(rs, part)
				part = ""
			}
		} else {
			part += string(arg)
		}
	}
	if part != "" {
		rs = append(rs, part)
	}
	return rs
}
