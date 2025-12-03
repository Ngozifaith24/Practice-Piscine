package main

import "fmt"

func DigitLen(n, base int) int {
	if base > 36 || base < 2 {
		return -1
	}
	if n == 0 {
		return 1
	}
	if n < 0 {
		n *= -1
	}
	var count int
	for n > 0 {
		n = n/base
		count++
	}
	return count
}