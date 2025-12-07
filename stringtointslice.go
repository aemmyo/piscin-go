package piscine

func StringToIntSlice(str string) []int {
	var intSlice []int // nil slice by default
	for _, char := range str {
		intSlice = append(intSlice, int(char))
	}
	return intSlice
}

