package main

import (
	"fmt"
	"sort"
)

func main() {
	nums := []int{5, 6, 5, 6}
	sums := pairSums(nums, 11)
	fmt.Printf("%v\n", sums)
}

func pairSums(nums []int, target int) [][]int {
	result := make([][]int, 0)
	if len(nums) < 2 {
		return result
	}
	sort.Slice(nums, func(i, j int) bool {
		return nums[i] < nums[j]
	})

	left, right := 0, len(nums)-1
	for left < right {
		if nums[left]+nums[right] == target {
			result = append(result, []int{nums[left], nums[right]})
			left++
			right--
			continue
		} else if nums[left]+nums[right] < target {
			left++
		} else {
			right--
		}
	}
	return result
}
