package piscine

func TrimAtoi(s string) int {
	var result int
	sign := 1
	i := 0

	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}

	if i < len(s) && (s[i] == '-' || s[i] == '+') {
		if s[i] == '-' {
			sign = -1
		}
		i++
	}

	for i < len(s) && (s[i] >= '0' && s[i] <= '9') {
		result = result*10 + int(s[i]-'0')
		i++
	}

	return result * sign
}
