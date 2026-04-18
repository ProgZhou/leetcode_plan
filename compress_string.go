package main

import (
	"fmt"
	"strconv"
)

func main() {
	s := "aabcccccaaa"
	s2 := compressString(s)
	fmt.Println(s2)
}

func compressString(s string) string {
	if len(s) == 0 {
		return s
	}
	i, j := 0, 0
	compress := ""
	for i < len(s) {
		j = i + 1
		for j < len(s) && s[i] == s[j] {
			j++
		}
		compress += s[i : i+1]
		compress += strconv.Itoa(j - i)
		i = j
	}
	if len(compress) >= len(s) {
		return s
	}
	return compress
}
