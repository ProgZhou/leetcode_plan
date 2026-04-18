package main

import "fmt"

func main() {
	parenthesis := generateParenthesis(3)
	fmt.Printf("result = %v\n", parenthesis)
}

var result []string

func generateParenthesis(n int) []string {
	result = make([]string, 0)
	backtrace(0, 0, n, "")
	return result
}

func backtrace(l, r, n int, s string) {
	if l > n || r > n {
		return
	}
	if l == n && r == n {
		result = append(result, s)
		return
	}
	if l >= r {
		//放左括号
		backtrace(l+1, r, n, s+"(")
		//放右括号
		backtrace(l, r+1, n, s+")")
	}
}
