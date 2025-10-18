package piscine

import "os"

func PrintNbrInOrder(n int) {
	if n == 0 {
		os.Stdout.Write([]byte("0"))
		return
	}
	digits := []int{}

	for n > 0 {
		digit := n % 10
		digits = append(digits, digit)
		n /= 10
	}

	for i := 0; i < len(digits); i++ {
		for j := i + 1; j < len(digits); j++ {
			if digits[i] > digits[j] {
				digits[i], digits[j] = digits[j], digits[i]
			}
		}
	}
	for _, digit := range digits {
		os.Stdout.Write([]byte{byte(digit + '0')})
	}
}
