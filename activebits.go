package piscine

func ActiveBits(n int) int {
	count := 0
	for n != 0 {
		if n&1 == 1 { // check if the least significant bit is 1
			count++
		}
		n = n >> 1 // shift right by 1 to check next bit
	}
	return count
}
