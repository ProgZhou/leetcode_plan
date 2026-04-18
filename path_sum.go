package main

import (
	"Golang/leetcode_plan/tree_node"
	"fmt"
)

func main() {
	root := &tree_node.TreeNode{
		Val:   1,
		Left:  nil,
		Right: nil,
	}
	sum := pathSum(root, 1)
	fmt.Println(sum)
}

var ways int = 0

//双递归，外层遍历树的每个节点，内层查找是否有符合要求的路径
func pathSum(root *tree_node.TreeNode, sum int) int {
	if root == nil {
		return 0
	}
	preTravel(root, sum)
	pathSum(root.Left, sum)
	pathSum(root.Right, sum)
	return ways
}

func preTravel(root *tree_node.TreeNode, tempSum int) {
	if root == nil {
		return
	}
	tempSum -= root.Val
	if tempSum == 0 {
		//如果不要求到叶子节点，则不需要return
		ways++
	}
	preTravel(root.Left, tempSum)
	preTravel(root.Right, tempSum)
}
