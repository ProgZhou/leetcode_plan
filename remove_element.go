package main

import "fmt"

func main() {
	nums := []int{0, 1, 2, 2, 3, 0, 4, 2}
	element := removeElement(nums, 2)
	fmt.Printf("k = %d, nums = [%v]\n", element, nums)
}

func removeElement(nums []int, val int) int {
	slow, fast := 0, 0
	for fast < len(nums) {
		for fast < len(nums) && nums[fast] == val {
			fast++
		}
		if fast < len(nums) {
			nums[slow] = nums[fast]
			slow++
		}
		fast++
	}
	return slow
}
