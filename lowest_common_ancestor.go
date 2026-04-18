package main

import "Golang/leetcode_plan/tree_node"

func main() {

}

func lowestCommonAncestor(root *tree_node.TreeNode, p *tree_node.TreeNode, q *tree_node.TreeNode) *tree_node.TreeNode {
	//公共祖先表示：左子树出现p、右子树出现q；或者左子树出现q，右子树出现p
	if root == p || root == q || root == nil {
		return root
	}

	//遍历左子树
	left := lowestCommonAncestor(root.Left, p, q)
	//遍历右子树
	right := lowestCommonAncestor(root.Right, p, q)

	//判断是否找到公共祖先 如果左右子树均找到了，则当前节点为公共祖先节点
	if left != nil && right != nil {
		return root
	}

	//p、q均在左子树上，则继续往下找
	if left != nil && right == nil {
		return left
	} else if left == nil && right != nil {
		//p、q均在右子树上，则继续往下找
		return right
	} else {
		return nil
	}

}
