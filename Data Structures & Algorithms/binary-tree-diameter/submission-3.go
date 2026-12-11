/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func maxHeight(root *TreeNode) (h, d int) {
	if root == nil {
		return 0, 0
	}
	lh, ld := maxHeight(root.Left)
	rh, rd := maxHeight(root.Right)
	return max(lh, rh) + 1, max(lh + rh, ld, rd)
}

func diameterOfBinaryTree(root *TreeNode) int {
	_, d := maxHeight(root)
	return d
}
