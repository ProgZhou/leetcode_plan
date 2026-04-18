package main

import (
	"fmt"
	"sort"
)

func main() {
	nums := []int{-1, 0, 1, 2, -1, -4}
	result := threeSum(nums)
	fmt.Printf("%v\n", result)
}

func threeSum(nums []int) [][]int {
	sort.Slice(nums, func(i, j int) bool {
		return nums[i] < nums[j]
	})
	result := make([][]int, 0)
	if nums[0] > 0 {
		return result
	}
	if nums[len(nums)-1] < 0 {
		return result
	}
	//外层循环确定第三个数
	for i := 0; i < len(nums); i++ {
		//去重操作
		if i > 0 && nums[i-1] == nums[i] {
			continue
		}
		//内层双指针确定后面两个数
		left, right := i+1, len(nums)-1
		for left < right {
			sum := nums[i] + nums[left] + nums[right]
			if sum == 0 {
				result = append(result, []int{nums[i], nums[left], nums[right]})
				//去重操作
				for left < right && nums[left] == nums[left+1] {
					left++
				}
				for left < right && nums[right-1] == nums[right] {
					right--
				}
				left++
				right--
			} else if sum > 0 {
				right--
			} else {
				left++
			}
		}
	}
	return result
}
