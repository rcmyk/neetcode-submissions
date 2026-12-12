/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func rightSideView(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}
    // so basically at each level we want to take the right most item
	q := []*TreeNode{root}
	res := []int{}
	for len(q) > 0 {
		n := len(q)
		res = append(res, q[n-1].Val)
		for _, n := range q[:n] {
			if n.Left != nil {
				q = append(q, n.Left)
			}
			if n.Right != nil {
				q = append(q, n.Right)
			}
		}
		q = q[n:]
	}
	return res
}
