package main

import "fmt"

func main() {
	a, b := 300, 3204
	d, x, y := extendedGCD(a, b)
	fmt.Printf("gcd(%d, %d) = %d\n", a, b, d)
	fmt.Printf("%d·(%d) + %d·(%d) = %d\n", a, x, b, y, d)
}

func extendedGCD(a, b int) (int, int, int) {
	oldR, r := a, b
	oldX, x := 1, 0
	oldY, y := 0, 1

	for r != 0 {
		q := oldR / r
		oldR, r = r, oldR-q*r
		oldX, x = x, oldX-q*x
		oldY, y = y, oldY-q*y
	}

	return oldR, oldX, oldY
}
