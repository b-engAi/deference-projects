package piscine

func JumpOver(str string) string {
	if len(str) < 3 {
		return "\n"
	}
	rs := ""
	for i := 2; i < len(str); i = i + 3 {
		rs += string(str[i])
	}
	return rs + "\n"
}
