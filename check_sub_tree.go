package main

import (
	"Golang/leetcode_plan/tree_node"
	"fmt"
)

func main() {
	t1 := tree_node.BuildTreeFromArray([]int{1, 2, 3, -1, 4, 5, 6}, 0)
	t2 := tree_node.BuildTreeFromArray([]int{3, 5, 6}, 0)
	//t2 := tree_node.BuildTreeFromArray([]int{2, -1, 6}, 0)

	isSubTree := checkSubTree(t1, t2)
	fmt.Println(isSubTree)
}

func checkSubTree(t1 *tree_node.TreeNode, t2 *tree_node.TreeNode) bool {
	if t1 == nil && t2 == nil {
		return true
	}

	if t1 == nil && t2 != nil {
		return false
	}

	if t1 != nil && t2 == nil {
		return false
	}

	root := subTree(t1, t2)
	if root {
		return root
	}
	left := checkSubTree(t1.Left, t2)
	right := checkSubTree(t1.Right, t2)

	return left || right
}

func subTree(t1, t2 *tree_node.TreeNode) bool {
	if t1 == nil && t2 == nil {
		return true
	}

	if t1 == nil && t2 != nil {
		return false
	}

	if t1 != nil && t2 == nil {
		return false
	}

	if t1.Val != t2.Val {
		return false
	}

	left := subTree(t1.Left, t2.Left)
	right := subTree(t1.Right, t2.Right)

	return left && right
}
