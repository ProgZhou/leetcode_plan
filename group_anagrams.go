package main

import (
	"fmt"
	"sort"
)

func main() {
	strs := []string{"eat", "tea", "tan", "ate", "nat", "bat"}
	result := groupAnagrams(strs)
	for _, v := range result {
		fmt.Printf("%v\n", v)
	}
}

func groupAnagrams(strs []string) [][]string {
	result := make([][]string, 0)
	hash := make(map[string][]string, 0)
	for _, str := range strs {
		s := sortString(str)
		if list, ok := hash[s]; !ok {
			list = make([]string, 0)
			list = append(list, str)
			hash[s] = list
		} else {
			list = append(list, str)
			hash[s] = list
		}
	}
	for _, v := range hash {
		result = append(result, v)
	}
	return result
}

func sortString(str string) string {
	charSlice := []rune(str)

	sort.Slice(charSlice, func(i, j int) bool {
		return charSlice[i] < charSlice[j]
	})
	return string(charSlice)
}
