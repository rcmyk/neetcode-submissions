/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func abs(a int)  int {
	if a < 0 {return -a}
	return a
}


func dfs(root *TreeNode) (cnt int, unbal bool) {
	if root == nil {
		return 0, false // NULL is a blanced tree
	}
	leftCnt, leftUnbal := dfs(root.Left)
	if leftUnbal {
		return -1, true
	}
	rightCnt, rightUnbal := dfs(root.Right)
	if rightUnbal {
		return -1, true
	}
	if abs(leftCnt - rightCnt) > 1 {return -1, true}
	return max(leftCnt, rightCnt) + 1, false
}

func isBalanced(root *TreeNode) bool {
    _, unbal := dfs(root)
	return !unbal
}
