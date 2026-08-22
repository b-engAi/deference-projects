package piscine

func ConcatParams(args []string) string {
	rs := ""

	for i, arg := range args {
		if i > 0 {
			rs += "\n"
		}
		rs += arg
	}

	return rs
}
