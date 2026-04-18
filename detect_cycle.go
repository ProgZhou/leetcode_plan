package main

import "Golang/leetcode_plan/list_node"

func main() {

}

func detectCycle(head *list_node.ListNode) *list_node.ListNode {
	if head.Next == nil {
		return nil
	}
	left, right := head, head
	//快慢指针，相交则说明有环
	for right != nil && right.Next != nil {
		left = left.Next
		right = right.Next.Next
		if left == right {
			//一个从链表头开始，一个从相交点开始，再次相交的地方就是环形头
			cur, node := head, left
			for cur != node {
				cur = cur.Next
				node = node.Next
			}
			return cur
		}
	}
	return nil
}
