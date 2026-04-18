package list_node

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func BuildLinkListFromArray(nums []int) *ListNode {
	if len(nums) == 0 {
		return nil
	}
	head := &ListNode{
		Val:  nums[0],
		Next: nil,
	}
	ptr := head
	for i := 1; i < len(nums); i++ {
		cur := &ListNode{
			Val:  nums[i],
			Next: nil,
		}
		ptr.Next = cur
		ptr = cur
	}
	return head
}

func TravelList(head *ListNode) {
	cur := head
	for cur != nil {
		if cur == head {
			fmt.Printf("[%d, ", cur.Val)
		} else if cur != nil && cur.Next == nil {
			fmt.Printf("%d]", cur.Val)
		} else {
			fmt.Printf("%d, ", cur.Val)
		}
		cur = cur.Next
	}
	fmt.Println()
}
