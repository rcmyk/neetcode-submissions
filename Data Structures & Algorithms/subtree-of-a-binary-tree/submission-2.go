/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isSameTree(a, b *TreeNode) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Val == b.Val && 
			isSameTree(a.Left, b.Left) && 
			isSameTree(a.Right, b.Right)
}

func isSubtree(root *TreeNode, subRoot *TreeNode) bool {
    if root == nil || subRoot == nil {
		return root == subRoot // true if both nil
	}
	return isSameTree(root, subRoot) || 
		isSubtree(root.Left, subRoot) || 
		isSubtree(root.Right, subRoot)
}
