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
	var dfs func (root *TreeNode)
	dfs = func (root *TreeNode) {
		if root == nil {
			return
		}
		dfs(root.Left)
		if k > 0 {
			k--
			res = root.Val
		}
		dfs(root.Right)
	}
	dfs(root)
	return res
}
