package main

import (
	"Golang/go-leetcode/function"
	"fmt"
)

func main() {
	nums := []int{2, 7, 9, 3, 1}
	fmt.Printf("result = %d\n", rob(nums))
}

func rob(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	}
	if len(nums) == 2 {
		return function.Max(nums[0], nums[1])
	}
	dp := make([]int, len(nums))
	dp[0] = nums[0]
	for i := 1; i < len(nums); i++ {
		dp[i] = nums[i]
		if i < 2 {
			dp[i] = function.Max(dp[i], dp[i-1])
		} else {
			dp[i] = function.Max(dp[i-1], dp[i]+dp[i-2])
		}
	}
	return dp[len(nums)-1]
}
