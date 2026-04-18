package main

import (
	"Golang/leetcode_plan/tree_node"
	"fmt"
)

func main() {
	array := []int{5, 3, 6, 2, 4, -1, -1, 1}
	root := BuildTreeFromArray(array, 0)
	successor := inorderSuccessor(root, root.Left)
	fmt.Printf("%v\n", successor)
}

var nums []*tree_node.TreeNode

func inorderSuccessor(root *tree_node.TreeNode, p *tree_node.TreeNode) *tree_node.TreeNode {

	midTravel(root)
	idx := 0
	for idx < len(nums) {
		if nums[idx] == p {
			break
		}
		idx++
	}
	idx++
	if idx < len(nums) {
		return nums[idx]
	} else {
		return nil
	}
}

func BuildTreeFromArray(nums []int, index int) *tree_node.TreeNode {
	if index >= len(nums) {
		return nil
	}
	root := &tree_node.TreeNode{
		Val:   nums[index],
		Left:  nil,
		Right: nil,
	}
	root.Left = BuildTreeFromArray(nums, 2*index+1)
	root.Right = BuildTreeFromArray(nums, 2*index+2)
	return root
}

func midTravel(root *tree_node.TreeNode) {
	if root == nil {
		return
	}
	midTravel(root.Left)
	nums = append(nums, root)
	midTravel(root.Right)
}
