package main

import (
	"Golang/leetcode_plan/tree_node"
	"fmt"
)

func main() {
	root := tree_node.BuildTreeFromArray([]int{1, 2, 2, 3, 3, -1, -1, 4, 4}, 0)
	balanced := isBalanced(root)
	fmt.Println(balanced)
}

func isBalanced(root *tree_node.TreeNode) bool {
	if root == nil {
		return true
	}
	h := height(root)
	if h == -1 {
		return false
	}
	return true
}

//求二叉树的高度
func height(root *tree_node.TreeNode) int {
	if root == nil {
		return 0
	}

	left := height(root.Left)
	right := height(root.Right)
	//如果左子树的高度与右子树的高度相差大于1则直接返回-1
	if abs(left-right) > 1 || left == -1 || right == -1 {
		return -1
	}
	if left > right {
		return left + 1
	} else {
		return right + 1
	}
}

func abs(a int) int {
	if a < 0 {
		return a * -1
	}
	return a
}
