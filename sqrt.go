package piscine

func sqrtRecursive(nb, x int) int {
	if x*x == nb {
		return x
	}
	if x*x > nb {
		return 0
	}
	return sqrtRecursive(nb, x+1)
}

func Sqrt(nb int) int {
	if nb < 0 {
		return 0
	}
	return sqrtRecursive(nb, 1)
}
