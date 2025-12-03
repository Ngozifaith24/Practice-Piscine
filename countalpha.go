package main

import "fmt"


func main() {
	fmt.Println(countAlpha("Hello world"))
	fmt.Println(countAlpha("H e l l o"))
	fmt.Println(countAlpha("H1e2l3l4o"))
}

func countAlpha(s string)int {
	count := 0
	for _, alp := range s {
		if (alp >= 'a' && alp <= 'z') || (alp >= 'A' && alp <= 'Z') {
			count++
		}
	}
	return count
}