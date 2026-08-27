package piscine

import "fmt"

func isprimerecursive(nb, div int) bool {
	if nb < 2 {
		return false
	} else if div*div > nb {
		return true
	} else if nb%div == 0 {
		return false
	}
	return isprimerecursive(nb, div+1)
}

func IsPrime(nb int) bool {
	return isprimerecursive(nb, 2)
}

func main() {
	fmt.Print(IsPrime(2))
}
