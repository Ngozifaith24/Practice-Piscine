package main

import "fmt"

func main() {
	fmt.Println(countChar("Hello World", '1'))
	fmt.Println(countChar("5 balloons", 5))
	fmt.Println(countChar(" ", ' '))
	fmt.Println(countChar("The 7 deadly sins", '7'))
}


func countChar(str string , c rune) int {
	if len(str) == 0 {
		return 0
	}
	count := 0
	for _, char := range str {
		if char == c {
			count++
		}
	}
	return count
}