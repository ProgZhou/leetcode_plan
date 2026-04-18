package main

import (
	"Golang/leetcode_plan/list_node"
)

func main() {
	nums := []int{1, 1, 1, 1, 1, 2}
	head := list_node.BuildLinkListFromArray(nums)
	list_node.TravelList(head)
	newHead := removeDuplicateNodes(head)
	list_node.TravelList(newHead)
}

func removeDuplicateNodes(head *list_node.ListNode) *list_node.ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	//hash表存储遍历过的值
	hash := make(map[int]bool)
	cur := head
	hash[head.Val] = true
	for cur != nil {
		next := cur.Next
		ok := false
		if next != nil {
			_, ok = hash[next.Val]
		}
		//遍历判断是否有重复的值
		for next != nil && ok {
			next = next.Next
			if next != nil {
				_, ok = hash[next.Val]
			} else {
				ok = false
			}
		}
		if next != nil {
			hash[next.Val] = true
		}
		cur.Next = next
		cur = next
	}
	return head
}
