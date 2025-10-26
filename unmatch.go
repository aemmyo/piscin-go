package piscine

func Unmatch(a []int) int {
	for i := 0; i < len(a); i++ {
		pairFound := false
		for j := i + 1; j < len(a); j++ {
			if a[i] == a[j] {
				// Remove both elements by swapping with the last elements
				a[j], a[len(a)-1] = a[len(a)-1], a[j]
				a = a[:len(a)-1]
				a[i], a[len(a)-1] = a[len(a)-1], a[i]
				a = a[:len(a)-1]
				pairFound = true
				i-- // stay at the same index for the next iteration
				break
			}
		}
		if !pairFound {
			return a[i]
		}
	}
	return -1
}
