/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func maxHeight(root *TreeNode, d *int) (h int) {
	if root == nil {
		return 0
	}
	mhl := maxHeight(root.Left, d)
	mhr := maxHeight(root.Right, d)
	h =  max(mhl, mhr) + 1
	*d = max(*d, mhl + mhr + 1)
	return
}

func diameterOfBinaryTree(root *TreeNode) int {
	var d int
	maxHeight(root, &d)
	return d - 1
}
