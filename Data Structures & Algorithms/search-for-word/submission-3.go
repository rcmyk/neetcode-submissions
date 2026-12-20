func exist(board [][]byte, word string) bool {
	seen := make([][]bool, len(board))
	for i := range seen {
		seen[i] = make([]bool, len(board[i]))
	}

	reset := func() {
		for i := range seen {
			for j := range seen[i] {
				seen[i][j] = false
			}
		}
	}

	var search func(i, j, wi int) bool 
	search = func(i, j, wi int) bool {
		// we passed the word, meaning we found it, handles 1 char word or in boundary
		if wi >= len(word) { return true } 

		if i < 0 || i >= len(board) { return false }
		if j < 0 || j >= len(board[i]) { return false }
		if seen[i][j] { return false }
		if board[i][j] != word[wi] {
			return false
		}

		seen[i][j] = true
		res := search(i + 1, j, wi + 1) || 
			   search(i, j + 1, wi + 1) ||
			   search(i - 1, j, wi + 1) ||
			   search(i, j - 1, wi + 1)
		// we have explored all sides starting current position
		seen[i][j] = false
		return res
	}

	for i := range board {
		for j := range board[i] {
			if search(i, j, 0) {
				return true
			}
			reset()
		}
	}

	return false
}
