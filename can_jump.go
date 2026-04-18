package main

import "fmt"

func main() {
	nums := []int{3, 1, 2, 0, 1, 4, 0, 7}
	fmt.Printf("result = %v\n", canJump(nums))
}

func canJump(nums []int) bool {
	if nums[0] == 0 {
		return false
	}
	if len(nums) == 1 {
		return true
	}
	dp := make([]bool, len(nums))
	for i := 0; i < len(nums); i++ {
		if i+nums[i] >= len(nums)-1 {
			dp[i] = true
		}
	}
	if dp[0] {
		return true
	}
	for i := len(nums) - 2; i >= 0; i-- {
		if nums[i] == 0 || dp[i] {
			continue
		}
		for j := 1; j <= nums[i]; j++ {
			dp[i] = dp[i] || dp[i+j]
		}
	}
	return dp[0]
}
