/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */


func isValid(node *TreeNode, minVal, maxVal int) bool {
	if node == nil {
		return true
	}

	if node.Val <= minVal || node.Val >= maxVal { // wrong
		return false
	}

	return isValid(node.Left, minVal, node.Val) && 
			isValid(node.Right, node.Val, maxVal) 
}


func isValidBST(root *TreeNode) bool {
	return isValid(root, -2000000000, 2000000000)
}
