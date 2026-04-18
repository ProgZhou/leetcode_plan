package main

import "fmt"

func main() {
	s1 := "abcc"
	s2 := "bcaa"
	permutation := CheckPermutation(s1, s2)
	fmt.Println(permutation)
}

func CheckPermutation(s1 string, s2 string) bool {
	if len(s1) != len(s2) {
		return false
	}

	hash := make(map[uint8]int)
	for i := 0; i < len(s1); i++ {
		if value, ok := hash[s1[i]]; ok {
			hash[s1[i]] = value + 1
		} else {
			hash[s1[i]] = 1
		}
	}
	for i := 0; i < len(s2); i++ {
		if value, ok := hash[s2[i]]; ok {
			hash[s2[i]] = value - 1
		} else {
			return false
		}
	}
	for _, value := range hash {
		if value != 0 {
			return false
		}
	}
	return true

}
