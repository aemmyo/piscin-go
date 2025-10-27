package piscine

func ReverseMenuIndex(menu []string) []string {
	length := 0
	// Calculate length manually (since we can't use len() according to constraints)
	for range menu {
		length++
	}

	// Create a new slice with the same length
	result := make([]string, length)

	// Reverse the order
	for i := 0; i < length; i++ {
		result[i] = menu[length-1-i]
	}

	return result
}
