/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func goodNodes(root *TreeNode) int {
    var dfs func(node *TreeNode, maxVal int)
	var goodNodes int = 0 // Root node always good node
	dfs = func(node *TreeNode, maxVal int) {
		if node == nil { return }
		if node.Val >= maxVal {
			goodNodes += 1
		}

		dfs(node.Left, max(maxVal, node.Val))
		dfs(node.Right, max(maxVal, node.Val))
	}

	dfs(root, root.Val)
	
	return goodNodes
}
