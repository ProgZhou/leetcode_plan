package main

import (
	"fmt"
	"strings"
)

func main() {
	s1 := "waterbottle"
	s2 := "erbottlewat"
	flipedString := isFlipedString(s1, s2)
	fmt.Println(flipedString)
}

func isFlipedString(s1 string, s2 string) bool {
	if len(s1) != len(s2) {
		return false
	}

	ss := s2 + s2
	return strings.Contains(ss, s1)
}
