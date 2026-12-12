/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func lowestCommonAncestor(root *TreeNode, p *TreeNode, q *TreeNode) *TreeNode {
    // Three cases
	// 1. Root is the lowest common ancestor
	// 2. Root.Left is the lowest common ancestor
	// 2. Root.Right is the lowest common ancestor

	if root == nil {
		return root
	}
	if p.Val > q.Val {
		p, q = q, p
	}
	if p.Val <= root.Val && q.Val >= root.Val {
		return root
	}
	if q.Val < root.Val {
		return lowestCommonAncestor(root.Left, p, q)
	}
	if p.Val > root.Val {
		return lowestCommonAncestor(root.Right, p, q)
	}
	panic("should not reach here")
}
