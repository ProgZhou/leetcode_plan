package main

import "fmt"

func main() {
	astr := "abc"
	unique := isUnique(astr)
	fmt.Println(unique)
}

func isUnique(astr string) bool {
	//hash表，将字符串的每个字母记录下来
	hash := make(map[uint8]int)
	for i := 0; i < len(astr); i++ {
		if _, ok := hash[astr[i]]; ok {
			return false
		}
		hash[astr[i]] = 1
	}
	return true
}
