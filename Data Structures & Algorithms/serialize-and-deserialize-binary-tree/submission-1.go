/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

// Let's try with preorder + inorder data

type Codec struct {
	
}

func Constructor() Codec {
    return Codec{}
}

// Serializes a tree to a single string.
func (this *Codec) serialize(root *TreeNode) string {
	var result []string
	var dfs func(root *TreeNode)
	dfs = func(root *TreeNode) {
		if root == nil {
			result = append(result, "nil")
			return
		}
		result = append(result, strconv.Itoa(root.Val))
		dfs(root.Left)
		dfs(root.Right)
	}
	dfs(root)
	return strings.Join(result, ",")
}

// Deserializes your encoded data to tree.
func (this *Codec) deserialize(data string) *TreeNode {
	preorder := strings.Split(data, ",")
	i := 0 // preorder iter index
	var dfs func() *TreeNode
	dfs = func() *TreeNode {
		if i >= len(preorder) {
			return nil
		}

		v := preorder[i]
		i++

		if v == "nil" {
			return nil
		}

		val, err := strconv.Atoi(v)
		if err != nil { panic(err) }

		root := &TreeNode{Val: val}
		root.Left = dfs()
		root.Right = dfs()

		return root
	}
	return dfs()
}
