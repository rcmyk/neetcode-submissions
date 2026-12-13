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

	var dfs func(node *TreeNode) (rootMax, pathMax int)
	dfs = func(node *TreeNode) (rootMax, pathMax int) {
		if node == nil {
			return 0, 0
		}

		_, pathMaxL := dfs(node.Left)
		_, pathMaxR := dfs(node.Right)

		rootMax = max(node.Val,  
			node.Val + pathMaxL, 
			node.Val + pathMaxR, 
			node.Val + pathMaxL + pathMaxR)	

		pathMax = max(node.Val + pathMaxL, node.Val + pathMaxR, node.Val)

		maximum = max(maximum, rootMax)

		return
	}

	dfs(root)
	return maximum
}
