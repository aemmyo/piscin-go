package piscine

func TrimAtoi(s string) int {
	result := 0
	sign := 1
	started := false

	for i := 0; i < len(s); i++ {
		char := s[i]

		if char >= '0' && char <= '9' {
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
