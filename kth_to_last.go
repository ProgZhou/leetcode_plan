package main

import (
	"Golang/leetcode_plan/list_node"
	"fmt"
)

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	k := 3
	head := list_node.BuildLinkListFromArray(nums)
	last := kthToLast(head, k)
	fmt.Println(last)
}

func kthToLast(head *list_node.ListNode, k int) int {
	ptr, kth := head, head
	for i := 1; i <= k; i++ {
		if ptr != nil {
			ptr = ptr.Next
		}
	}
	for ptr != nil {
		kth = kth.Next
		ptr = ptr.Next
	}
	return kth.Val
}
