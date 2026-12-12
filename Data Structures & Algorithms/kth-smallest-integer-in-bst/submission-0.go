/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

// how do you print a binary tree in sorted order?



func kthSmallest(root *TreeNode, k int) int {
	res := 0
	swaps := k
	var dfs func (root *TreeNode)
	dfs = func (root *TreeNode) {
		if root == nil {
			return
		}
		dfs(root.Left)
		if swaps > 0 {
			swaps -= 1
			res = root.Val
		}
		dfs(root.Right)
	}
	dfs(root)
	return res
}
