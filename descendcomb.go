package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	first := true

	for i := 99; i >= 0; i-- {
		for j := i - 1; j >= 0; j-- {
			if !first {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			printTwoDigits(i)
			z01.PrintRune(' ')
			printTwoDigits(j)
			first = false
		}
	}
	z01.PrintRune('\n')
}

func printTwoDigits(n int) {
	z01.PrintRune(rune(n/10 + '0'))
	z01.PrintRune(rune(n%10 + '0'))
}

}
