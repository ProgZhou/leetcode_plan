package main

import "fmt"

func main() {
	nums := []int{2, 3, 1, 2, 4, 3}
	fmt.Printf("result = %d\n", minSubArrayLen(4, nums))
}

func minSubArrayLen(target int, nums []int) int {
	left, right := 0, 0
	sum := 0
	minLen := len(nums) + 1
	for right < len(nums) {
		sum += nums[right]
		for left <= right && sum >= target {
			cur := right - left + 1
			if cur < minLen {
				minLen = cur
			}
			sum -= nums[left]
			left++
		}
		right++
	}
	if minLen == len(nums)+1 {
		return 0
	}
	return minLen
}
