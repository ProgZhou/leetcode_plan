package main

import (
	"Golang/leetcode_plan/list_node"
	"fmt"
)

func main() {
	//intersect := list_node.BuildLinkListFromArray([]int{8, 4, 5})
	//headA := list_node.BuildLinkListFromArray([]int{4, 1})
	//headB := list_node.BuildLinkListFromArray([]int{5, 0, 1})
	//cur := headA
	//for cur.Next != nil {
	//	cur = cur.Next
	//}
	//cur.Next = intersect
	//cur = headB
	//for cur.Next != nil {
	//	cur = cur.Next
	//}
	//cur.Next = intersect
	//list_node.TravelList(headA)
	//list_node.TravelList(headB)
	headA := list_node.BuildLinkListFromArray([]int{3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15})
	headB := &list_node.ListNode{
		Val:  2,
		Next: nil,
	}
	headB.Next = headA
	node := getIntersectionNode(headA, headB)
	fmt.Println(node.Val)
}
func getIntersectionNode(headA, headB *list_node.ListNode) *list_node.ListNode {
	if headA == nil || headB == nil {
		return nil
	}
	if headA == headB {
		return headA
	}
	//添加虚节点
	a := &list_node.ListNode{
		Val:  -1,
		Next: nil,
	}
	a.Next = headA
	b := &list_node.ListNode{
		Val:  -1,
		Next: nil,
	}
	b.Next = headB
	headA = a
	headB = b
	//统计每个节点的入度
	hash := make(map[*list_node.ListNode][]*list_node.ListNode)
	cur := headA.Next
	pre := headA
	for cur != nil {
		if array, ok := hash[cur]; ok {
			if array[0] != pre {
				array = append(array, pre)
			}
			hash[cur] = array
		} else {
			array = make([]*list_node.ListNode, 0)
			array = append(array, pre)
			hash[cur] = array
		}
		pre = cur
		cur = cur.Next

	}
	cur = headB.Next
	pre = headB
	for cur != nil {
		if array, ok := hash[cur]; ok {
			if array[0] != pre {
				array = append(array, pre)
			}
			hash[cur] = array
		} else {
			array = make([]*list_node.ListNode, 0)
			array = append(array, pre)
			hash[cur] = array
		}
		pre = cur
		cur = cur.Next
	}
	for k, v := range hash {
		if len(v) == 2 {
			return k
		}
	}
	return nil
}
