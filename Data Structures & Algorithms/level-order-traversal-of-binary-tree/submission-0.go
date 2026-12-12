/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func levelOrder(root *TreeNode) [][]int {
	if root == nil { return [][]int{} }
	queue := make([]*TreeNode, 0, 2000) // max nodes 2000
	queue = append(queue, root)

	results := make([][]int, 0)

	for len(queue) > 0 {
		ln := len(queue)
		tmp := make([]int, 0)
		for _, node := range queue[:ln] {
			if node == nil { continue }
			tmp = append(tmp, node.Val)	
			queue = append(queue, node.Left, node.Right)
		}
		if len(tmp) > 0 {
			results = append(results, tmp)
		}
		queue = queue[ln:]
	}

	return results
}
