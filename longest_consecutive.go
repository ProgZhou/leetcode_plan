package main

import (
	"fmt"
	"sort"
)

func main() {
	nums := []int{9, 1, 4, 7, 3, -1, 0, 5, 8, -1, 6}
	fmt.Println(longestConsecutive(nums))
	sort.Slice(nums, func(i, j int) bool {
		return nums[i] < nums[j]
	})
	fmt.Printf("%v\n", nums)
}

func longestConsecutive(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	count := 1
	hash := make(map[int]int)
	for i := 0; i < len(nums); i++ {
		hash[nums[i]] = nums[i]
	}

	for i := 0; i < len(nums); i++ {
		//如果存在前驱，说明这个元素已经被枚举过了
		if _, prefix := hash[nums[i]-1]; !prefix {
			temp := 1
			currentNum := nums[i]
			for {
				//从当前数开始枚举，是否存在currentNum+1的数
				_, ok := hash[currentNum+1]
				if ok {
					currentNum++
					temp++
				} else {
					break
				}
			}
			if temp > count {
				count = temp
			}
		}
	}
	return count
}
