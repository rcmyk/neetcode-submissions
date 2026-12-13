/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Neighbors []*Node
 * }
 */

func cloneGraph(node *Node) *Node {
	cache := make(map[*Node]*Node)
	var dfs func(*Node) *Node
	dfs = func(node *Node) *Node {
		if node == nil {
			return nil
		}
		if n, ok := cache[node]; ok {
			return n
		}
		cloned := &Node{
			Val:       node.Val,
			Neighbors: make([]*Node, len(node.Neighbors)),
		}
		cache[node] = cloned
		for i := range node.Neighbors {
			cloned.Neighbors[i] = dfs(node.Neighbors[i])
		}

		return cloned
	}
	return dfs(node)
}
