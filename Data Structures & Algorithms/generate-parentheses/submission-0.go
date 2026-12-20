func generateParenthesis(n int) []string {
	chars := "()"
	result := []string{}
	path := []byte{}
	var bt func(opening, closing int)
	bt = func(opening, closing int) {
		if closing > opening {
			return
		}
		if len(path) == 2*n {
			if opening == closing {
				result = append(result, string(path))
			}
			return
		}
		for i := 0; i < len(chars); i++ {
			o, c := opening, closing
			if chars[i] == '(' {
				o++
			}
			if chars[i] == ')' {
				c++
			}
			path = append(path, chars[i])
			bt(o, c)
			path = path[:len(path)-1]
		}
	}
	bt(0, 0)
	return result
}