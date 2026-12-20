func generateParenthesis(n int) []string {
	result := make([]string, 0, catalan(n))
	path := make([]byte, 0, 2 * n)

	var bt func(opening, closing int)
	bt = func(opening, closing int) {
		if len(path) == 2*n {
			result = append(result, string(path))
			return
		}
		if opening < n {
			path = append(path, '(')	
			bt(opening + 1, closing)
			path = path[:len(path)-1]
		}
		if closing < opening {
			path = append(path, ')')	
			bt(opening, closing + 1)
			path = path[:len(path)-1]
		}
	}
	bt(0, 0)
	return result
}


func catalan(n int) int {
	c := 1
	for i := 0; i < n; i++ {
		c = c * 2 * (2*i + 1) / (i + 2)
	}
	return c
}