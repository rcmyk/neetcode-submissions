/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func buildTree(preorder []int, inorder []int) *TreeNode {
	// build the lookup table from inorder
	idxLookup := make(map[int]int)
	for i, v := range inorder {
		idxLookup[v] = i
	}

	i := 0
	var build func (lo, hi int) *TreeNode

	build = func (lo, hi int) *TreeNode {
		if lo > hi {
			return nil
		}
	
		v := preorder[i]
		i++

		mid := idxLookup[v]

		root := &TreeNode{Val: v}

		root.Left = build(lo, mid - 1)
		root.Right = build(mid + 1, hi)

		return root
	}

	return build(0, len(preorder) - 1)
}
