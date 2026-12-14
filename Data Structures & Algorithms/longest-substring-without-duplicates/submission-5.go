func lengthOfLongestSubstring(s string) int {
	charIndex := make([]int, 256)
	for i := range charIndex {
		charIndex[i] = -1
	}

	left := 0
	result := 0
	for i, c := range s {
		if charIndex[c] >= left {
			left = charIndex[c] + 1
		}
		
		charIndex[c] = i
		result = max(result, i - left + 1)
	}
	return result
}
