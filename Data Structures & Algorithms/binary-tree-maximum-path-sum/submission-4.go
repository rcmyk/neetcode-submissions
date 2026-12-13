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

	var dfs func(node *TreeNode) (pathMax int)
	dfs = func(node *TreeNode) (pathMax int) {
		if node == nil {
			return 0
		}

		pathMaxL := max(0, dfs(node.Left))
		pathMaxR := max(0, dfs(node.Right))

		// Maximum rooted at current node
		rootMax := node.Val + pathMaxL + pathMaxR

		// Maximum path rooted at current node
		pathMax = node.Val + max(pathMaxL, pathMaxR)

		maximum = max(maximum, rootMax)

		return
	}

	dfs(root)
	return maximum
}
