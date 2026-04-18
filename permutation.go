package main

import "fmt"

func main() {
	S := "asdfg"
	r := permutation(S)
	fmt.Printf("res=[%v]\n", r)
}

var result []string

func permutation(S string) []string {
	list := make([]rune, 0)
	result = make([]string, 0)
	backtrace(list, []rune(S))
	return result
}

func backtrace(list, s []rune) {
	//当路径长度等于原字符串长度
	if len(list) == len(s) {
		result = append(result, string(list))
		return
	}

	for i := 0; i < len(s); i++ {
		if !contains(list, s[i]) {
			list = append(list, s[i])
		} else {
			continue
		}
		backtrace(list, s)
		list = list[:len(list)-1]
	}
}

func contains(list []rune, element rune) bool {
	for i := 0; i < len(list); i++ {
		if list[i] == element {
			return true
		}
	}
	return false
}
