/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func levelOrder(root *TreeNode) [][]int {
	if root == nil { 
		return [][]int{} 
	}

	queue := []*TreeNode{root}
	results := [][]int{}

	for len(queue) > 0 {
		n := len(queue)
		tmp := make([]int, n)
		for i, node := range queue[:n] {
			tmp[i] = node.Val
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		results = append(results, tmp)
		queue = queue[n:]
	}

	return results
}
