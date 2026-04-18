package main

import (
	"fmt"
	"math"
)

func main() {
	nums := []int{2, 3, 1, 1, 2, 4}
	fmt.Printf("result = %d\n", jump(nums))
}

func jump(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	dp := make([]int, len(nums))
	for i := len(dp) - 2; i >= 0; i-- {
		if nums[i] == 0 {
			dp[i] = math.MaxInt16
		} else {
			dp[i] = 1
		}
	}

	for i := len(dp) - 2; i >= 0; i-- {
		if i+nums[i]+1 >= len(nums) {
			dp[i] = 1
		} else {
			minStep := dp[i+1]
			for j := i + 1; j <= i+nums[i]; j++ {
				if dp[j] < minStep {
					minStep = dp[j]
				}
			}
			dp[i] += minStep
		}
	}
	return dp[0]
}
