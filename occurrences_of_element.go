package main

import "fmt"

func main() {
	nums := []int{1, 3, 1, 7}
	queries := []int{1, 3, 2, 4}
	fmt.Printf("index=%v\n", occurrencesOfElement(nums, queries, 1))
}

func occurrencesOfElement(nums []int, queries []int, x int) []int {
	hash := make(map[int][]int, len(nums))
	index := make([]int, len(queries))

	for i := 0; i < len(nums); i++ {
		if temp, ok := hash[nums[i]]; ok {
			temp = append(temp, i)
			hash[nums[i]] = temp
		} else {
			temp = []int{i}
			hash[nums[i]] = temp
		}
	}
	temp, ok := hash[x]
	if !ok {
		for i := 0; i < len(queries); i++ {
			index[i] = -1
		}
	} else {
		for i := 0; i < len(queries); i++ {
			if queries[i] <= len(temp) {
				index[i] = temp[queries[i]-1]
			} else {
				index[i] = -1
			}
		}
	}

	return index

}
