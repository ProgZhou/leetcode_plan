package main

import "fmt"

func main() {
	nums := []int{1, 1, 1, 2, 3, 3, 3, 3, 3, 4, 5, 5, 5, 5, 5, 6, 6, 6, 7}
	duplicates := removeDuplicates(nums)
	fmt.Println(duplicates)
}

func removeDuplicates(nums []int) int {
	if len(nums) < 2 {
		return len(nums)
	}
	slow, fast := 2, 2
	//逐个遍历数组中的元素，判断元素是否需要被保留
	for fast < len(nums) {
		if nums[slow-2] != nums[fast] {
			//保留nums[fast]元素
			nums[slow] = nums[fast]
			slow++
		}
		fast++
	}
	return slow
}
