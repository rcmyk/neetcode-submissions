/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isSameTree(p *TreeNode, q *TreeNode) bool {
	if p == nil || q == nil {
		return p == q // true if both nil, otherwise false
	}
	return p.Val == q.Val && 
		isSameTree(p.Left, q.Left) && 
		isSameTree(p.Right, q.Right)
}
