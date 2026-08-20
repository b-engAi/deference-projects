package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	program := []rune (os.Args[0])
	start := 0

	for i := 0; i < len(program); i++ {
		if program[i] == '/' {
			start = i + 1
		}
	}
	for i := start; i < len(program); i++ {
		z01.PrintRune(program[i])
	}
	z01.PrintRune('\n')
}
