package main

import (
	"Golang/leetcode_plan/tree_node"
	"fmt"
)

func main() {
	nums := []int{1, 1}
	root := tree_node.BuildTreeFromArray(nums, 0)
	bst := isValidBST(root)
	fmt.Println(bst)
}

func isValidBST(root *tree_node.TreeNode) bool {
	if root == nil {
		return true
	}

	return midTravel(root)

}

var prefix *tree_node.TreeNode = nil

func midTravel(cur *tree_node.TreeNode) bool {
	if cur == nil {
		return true
	}
	left := midTravel(cur.Left)
	//中序遍历，判断前一个节点是否大于当前节点的值
	if prefix != nil && cur.Val <= prefix.Val {
		return false
	}
	//记录前一个节点的值
	prefix = cur
	right := midTravel(cur.Right)
	return left && right
}
