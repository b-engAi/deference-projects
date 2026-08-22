// Empty file
package piscine

func Split(s, sep string) []string {
	var result []string
	part := ""

	for i := 0; i < len(s); {
		if i+len(sep) <= len(s) && s[i:i+len(sep)] == sep {
			result = append(result, part)
			part = ""
			i += len(sep)
		} else {
			part += string(s[i])
			i++
		}
	}

	if part != "" {
		result = append(result, part)
	}

	return result
}
