package main

import (
	"container/list"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	s := "100[leetcode]"
	fmt.Printf("result = %s\n", decodeString(s))
}

func decodeString(s string) string {
	stack := list.New()
	finalString := ""
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '[' {
			tmp := ""
			for stack.Front().Value.(string) != "]" {
				tmp += stack.Remove(stack.Front()).(string)
			}
			stack.PushFront(tmp)
		} else if strings.Contains("0123456789", s[i:i+1]) {
			index, k := i, i
			for k >= 0 && strings.Contains("0123456789", s[k:k+1]) {
				k--
				i--
			}
			tmp := ""
			for stack.Front() != nil && stack.Front().Value.(string) != "]" {
				tmp += stack.Remove(stack.Front()).(string)
			}
			if stack.Front() != nil {
				stack.Remove(stack.Front())
			}
			atoi, _ := strconv.Atoi(s[k+1 : index+1])
			tmpString := ""
			for j := 0; j < atoi; j++ {
				tmpString += tmp
			}
			stack.PushFront(tmpString)
			i++
		} else {
			stack.PushFront(s[i : i+1])
		}
	}
	for stack.Len() != 0 {
		finalString += stack.Remove(stack.Front()).(string)
	}
	return finalString
}
