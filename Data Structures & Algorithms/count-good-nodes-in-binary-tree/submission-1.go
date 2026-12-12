/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func dfs(node *TreeNode, maxVal int) int {
	if node == nil { return 0 }

	count := 0
	if node.Val >= maxVal {
		maxVal = node.Val
		count += 1
	}

	return count + 
			dfs(node.Left, maxVal) + 
			dfs(node.Right, maxVal)
}


func goodNodes(root *TreeNode) int {
	if root == nil { return 0 }
	return dfs(root, root.Val)
}
