package piscine

import (
	"unicode"
)

func TrimAtoi(s string) int {
	result := 0
	sign := 1
	started := false

	for _, char := range s {
		if unicode.IsDigit(char) {
			started = true
			result = result*10 + int(char-'0')
		} else if char == '-' && !started {
			sign = -1
			started = true
		} else if char == '+' && !started {
			started = true
		} else if started {
			break
		}
	}

	return result * sign
}
