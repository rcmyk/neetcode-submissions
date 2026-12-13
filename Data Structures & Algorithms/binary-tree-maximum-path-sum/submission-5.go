/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func maxPathSum(root *TreeNode) int {
	if root == nil { return 0 }
	maximum := root.Val

	var dfs func(node *TreeNode) int
	dfs = func(node *TreeNode)  int {
		if node == nil {
			return 0
		}

		pathMaxL := max(0, dfs(node.Left))
		pathMaxR := max(0, dfs(node.Right))

		// Maximum rooted at current node
		maximum = max(maximum, node.Val + pathMaxL + pathMaxR)
		// Maximum path rooted at current node
		return node.Val + max(pathMaxL, pathMaxR)
	}

	dfs(root)
	return maximum
}
