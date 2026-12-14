package main

import "fmt"

func main() {
	for n := 1; n <= 20; n++ {
		fmt.Printf("φ(%d) = %d\n", n, eulersFunction(n))
	}
}

func eulersFunction(n int) int {
	count := 0
	for i := 1; i <= n; i++ {
		if gcd(i, n) == 1 {
			count++
		}
	}

	return count
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
