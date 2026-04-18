package tree_node

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func BuildTreeFromArray(nums []int, index int) *TreeNode {
	if index >= len(nums) {
		return nil
	}
	if nums[index] == -1 {
		return nil
	}
	root := &TreeNode{
		Val:   nums[index],
		Left:  nil,
		Right: nil,
	}
	root.Left = BuildTreeFromArray(nums, 2*index+1)
	root.Right = BuildTreeFromArray(nums, 2*index+2)
	return root
}
