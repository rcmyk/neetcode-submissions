/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	if p.Val > q.Val {
		p, q = q, p // p < q
	}

	for root != nil {
		if p.Val > root.Val { // if p > root then q > root coz q > p
			root = root.Right
		} else if q.Val < root.Val {
			root = root.Left
		} else {
			return root
		}
	}
	return root
}
