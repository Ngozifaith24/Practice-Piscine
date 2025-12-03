package main 

import "fmt"

func main() {
	fmt.Println(checkNumber("Hello"))
	fmt.Println(checkNumber("Hello1"))
}


func checkNumber(s string) bool {
	cond := false
	for _, ch := range s {
		if ch >= '0' && ch < '9' {
			cond = true
		}
	}
	return cond
}
