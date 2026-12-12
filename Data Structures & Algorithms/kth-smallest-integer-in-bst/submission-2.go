/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func kthSmallest(root *TreeNode, k int) int {
	stack := []*TreeNode{}
	node := root
	
	for node != nil || len(stack) > 0 { // we have nodes to visit
		for node != nil { // go all the way left
			stack = append(stack, node)
			node = node.Left
		}

		// pop the last item, last item is the smallest one
		node = stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		k -= 1
		if k == 0 {
			return node.Val
		}

		node = node.Right
	}

	return -1
}
