package main

import "Golang/leetcode_plan/list_node"

func main() {
	head := list_node.BuildLinkListFromArray([]int{1, 1})
	node := partition(head, 0)
	list_node.TravelList(node)
}
func partition(head *list_node.ListNode, x int) *list_node.ListNode {
	if head == nil {
		return head
	}
	size := 0
	newHead := &list_node.ListNode{}
	cur := head
	pot := newHead
	for cur != nil {
		if cur.Val < x {
			if size == 0 {
				newHead.Val = cur.Val
				size++
			} else {
				pot.Next = &list_node.ListNode{
					Val:  cur.Val,
					Next: nil,
				}
				pot = pot.Next
				size++
			}
		}
		cur = cur.Next
	}
	cur = head
	for cur != nil {
		if cur.Val >= x {
			if size == 0 {
				newHead.Val = cur.Val
				size++
			} else {
				pot.Next = &list_node.ListNode{
					Val:  cur.Val,
					Next: nil,
				}
				pot = pot.Next
				size++
			}
		}
		cur = cur.Next
	}
	return newHead
}
