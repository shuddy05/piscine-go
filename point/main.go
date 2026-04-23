package main

import "github.com/01-edu/z01"

type point struct {
	x rune
	y rune
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}
	setPoint(points)
	for _, r := range []rune{
		'x', ' ', '=', ' ',
		'0' + points.x/10, '0' + points.x%10,
		',', ' ', 'y', ' ', '=', ' ',
		'0' + points.y/10, '0' + points.y%10,
		'\n',
	} {
		z01.PrintRune(r)
	}
}
