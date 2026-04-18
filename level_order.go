package main

import (
	"Golang/leetcode_plan/tree_node"
	"container/list"
	"fmt"
)

func main() {
	root := tree_node.BuildTreeFromArray([]int{3, 9, 20, -1, -1, 15, 7}, 0)
	order := levelOrder(root)
	fmt.Printf("%v\n", order)
}

func levelOrder(root *tree_node.TreeNode) [][]int {
	queue := list.New()
	result := make([][]int, 0)
	if root != nil {
		queue.PushBack(root)
	} else {
		return result
	}
	for queue.Len() != 0 {
		level := list.New()
		for queue.Len() != 0 {
			level.PushBack(queue.Remove(queue.Front()))
		}
		levelArray := make([]int, 0)
		for level.Len() != 0 {
			node := level.Remove(level.Front()).(*tree_node.TreeNode)
			levelArray = append(levelArray, node.Val)
			if node.Left != nil {
				queue.PushBack(node.Left)
			}
			if node.Right != nil {
				queue.PushBack(node.Right)
			}
		}
		result = append(result, levelArray)
	}
	return result
}
