package piscine

import "fmt"

func PrintNbrInOrder(n int) {
	if n == 0 {
		fmt.Print("0")
		return
	}

	var digitsCount [10]int

	// Count occurrences of each digit
	for n > 0 {
		digit := n % 10
		digitsCount[digit]++
		n /= 10
	}

	// Print digits in ascending order
	for digit := 0; digit <= 9; digit++ {
		for digitsCount[digit] > 0 {
			fmt.Print(digit)
			digitsCount[digit]--
		}
	}
}
