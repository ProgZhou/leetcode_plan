package main

import "fmt"

func main() {
	s := "abcdcabcdefac"
	fmt.Printf("result = %d\n", lengthOfLongestSubstring(s))
}

func lengthOfLongestSubstring(s string) int {
	if len(s) == 1 {
		return 1
	}

	hash := make(map[uint8]int, 0)
	left, right := 0, 0
	maxLen := 0
	for right < len(s) {
		index, ok := hash[s[right]]
		if ok {
			for left < index+1 {
				delete(hash, s[left])
				left++
			}
		} else {
			if right-left+1 > maxLen {
				maxLen = right - left + 1
			}
		}
		hash[s[right]] = right
		right++
	}
	return maxLen
}
