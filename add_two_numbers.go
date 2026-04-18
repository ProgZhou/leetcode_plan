package main

import "Golang/leetcode_plan/list_node"

func main() {
	l1 := list_node.BuildLinkListFromArray([]int{9, 9})
	l2 := list_node.BuildLinkListFromArray([]int{9})
	head := addTwoNumbers(l1, l2)
	list_node.TravelList(head)
}

func addTwoNumbers(l1 *list_node.ListNode, l2 *list_node.ListNode) *list_node.ListNode {
	cur1, cur2 := l1, l2
	sum := 0
	add := 0
	pre := cur1
	for cur1 != nil && cur2 != nil {
		sum = cur1.Val + cur2.Val + add
		add = sum / 10
		cur1.Val = sum % 10
		pre = cur1
		cur1 = cur1.Next
		cur2 = cur2.Next
	}

	for cur1 != nil {
		sum = cur1.Val + add
		cur1.Val = sum % 10
		add = sum / 10
		pre = cur1
		cur1 = cur1.Next
	}
	for cur2 != nil {
		node := &list_node.ListNode{}
		sum = cur2.Val + add
		node.Val = sum % 10
		add = sum / 10
		pre.Next = node
		pre = node
		cur2 = cur2.Next
	}
	if add == 1 {
		pre.Next = &list_node.ListNode{
			Val:  add,
			Next: nil,
		}
	}
	return l1
}
