package main

import "Golang/leetcode_plan/list_node"

func main() {

}
func deleteNode(node *list_node.ListNode) {
	nextNode := node.Next
	nextNext := nextNode.Next
	node.Val = nextNode.Val
	node.Next = nextNode.Next
	if nextNext != nil {
		nextNext.Next = nil
	}
}
