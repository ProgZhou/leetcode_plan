package main

import "fmt"

func main() {
	nums := []int{1, 5, -2, 3, 4, -3, 9, -7, 3, -1}
	fmt.Printf("result = %d\n", subarraySum(nums, 2))
}

func subarraySum(nums []int, k int) int {
	preSum := make([]int, len(nums)+1)
	count := 0
	//计算前缀和数组
	for i := 1; i <= len(nums); i++ {
		preSum[i] = preSum[i-1] + nums[i-1]
	}

	for i := 0; i < len(preSum); i++ {
		for j := i + 1; j < len(preSum); j++ {
			if preSum[j]-preSum[i] == k {
				count++
			}
		}
	}

	return count
}
