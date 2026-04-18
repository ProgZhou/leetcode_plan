package main

import "fmt"

func main() {
	S := "qqwer"
	r := permutationV2(S)
	fmt.Printf("reuslt = %v\n", r)
}

var res []string
var frequency map[string]bool

func permutationV2(S string) []string {
	res = make([]string, 0)
	visited := make([]bool, len(S))
	frequency = make(map[string]bool)
	dfs(make([]rune, 0), []rune(S), visited)
	return res
}

func dfs(list, s []rune, visited []bool) {
	if len(list) == len(s) {
		if _, ok := frequency[string(list)]; !ok {
			res = append(res, string(list))
			frequency[string(list)] = true
		}
		return
	}

	for i := 0; i < len(s); i++ {
		if !visited[i] {
			list = append(list, s[i])
			visited[i] = true
		} else {
			continue
		}
		dfs(list, s, visited)
		visited[i] = false
		list = list[:len(list)-1]
	}
}
