package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func NumFromBase(num int, base string) string {
	if num == 0 {
		return string(base[0])
	}

	result := ""
	mod := len(base)

	for num > 0 {
		result = string(base[num%mod]) + result
		num = num / mod
	}

	return result
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}
	setPoint(points)

	result := "x = " + NumFromBase(points.x, "0123456789") + ", y = " + NumFromBase(points.y, "0123456789") + "\n"

	for _, c := range result {
		z01.PrintRune(c)
	}
}
