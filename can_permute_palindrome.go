package main

import "fmt"

func main() {
	s := "tactcoa"
	palindrome := canPermutePalindrome(s)
	fmt.Println(palindrome)
}

func canPermutePalindrome(s string) bool {
	if len(s) == 1 {
		return true
	}
	hash := make(map[uint8]int)
	for i := 0; i < len(s); i++ {
		if value, ok := hash[s[i]]; ok {
			hash[s[i]] = value + 1
		} else {
			hash[s[i]] = 1
		}
	}
	count := 0
	for _, v := range hash {
		if v%2 == 1 {
			count++
		}
		if count > 1 {
			return false
		}
	}
	return true
}
