package piscine

func PrintNbrInOrder(n int) {
	if n == 0 {
		println("0")
		return
	}

	digits := []int{}

	for n > 0 {
		digits = append(digits, n%10)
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
		println(digit)
	}
}
