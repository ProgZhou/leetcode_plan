package main

import (
	"Golang/leetcode_plan/list_node"
	"fmt"
)

func main() {
	head := list_node.BuildLinkListFromArray([]int{1, 2, 3, 4, 5})
	p := head
	count := 0
	for p != nil {
		count++
		p = p.Next
	}
	fmt.Println(count)
	palindrome := isPalindrome(head)
	fmt.Println(palindrome)
}

/**
1,2,3,4,5,4,3,2,1
*/
func isPalindrome(head *list_node.ListNode) bool {
	if head.Next == nil {
		return true
	}
	p := head
	count := 0
	for p != nil {
		p = p.Next
		count++
	}
	left, right := head, head
	preLeft := left
	for right.Next != nil && right.Next.Next != nil {
		preLeft = left
		left = left.Next
		right = right.Next.Next
	}
	var pre *list_node.ListNode = nil
	cur := head
	next := cur.Next
	right = left.Next
	if count%2 == 0 {
		//反转链表
		for cur != right {
			cur.Next = pre
			pre = cur
			cur = next
			if cur != right {
				next = cur.Next
			}
		}
		for left != nil && right != nil {
			if left.Val != right.Val {
				return false
			}
			left = left.Next
			right = right.Next
		}
	} else {
		for cur != left {
			cur.Next = pre
			pre = cur
			cur = next
			if cur != left {
				next = cur.Next
			}
		}
		for preLeft != nil && right != nil {
			if preLeft.Val != right.Val {
				return false
			}
			preLeft = preLeft.Next
			right = right.Next
		}
	}
	return true
}
