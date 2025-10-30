package piscine

func ListForEach(l *List, f func(*NodeL)) {
	if l == nil || l.Head == nil {
		return
	}

	current := l.Head
	for current != nil {
		f(current)
		current = current.Next
	}
}
