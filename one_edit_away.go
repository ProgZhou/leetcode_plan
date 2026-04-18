package main

import (
	"Golang/go-leetcode/function"
	"fmt"
)

func main() {
	first, second := "", "a"
	away := oneEditAway(first, second)
	fmt.Println(away)
}

func oneEditAway(first string, second string) bool {
	if function.Abs(len(first)-len(second)) >= 2 {
		return false
	}
	if len(first) == len(second) && len(first) == 1 {
		return true
	}
	p1, p2 := 0, 0
	flag := 0
	if len(first) > len(second) {
		for p1 < len(first) {
			//相同
			if p2 < len(second) && first[p1] == second[p2] {
				p1++
				p2++
			} else {
				p1++
				flag++
				if flag > 1 {
					return false
				}
			}
		}
	} else if len(first) == len(second) {
		for p1 < len(first) {
			if first[p1] == second[p2] {
				p1++
				p2++
			} else {
				flag++
				p1++
				p2++
				if flag > 1 {
					return false
				}
			}
		}
	} else {
		for p2 < len(second) {
			if p1 < len(first) && first[p1] == second[p2] {
				p1++
				p2++
			} else {
				p2++
				flag++
				if flag > 1 {
					return false
				}
			}
		}
	}
	return true
}
