func lengthOfLongestSubstring(s string) int {
	seen := make(map[byte]bool)
	last := 0
	maxLength := 0
	for i := 0; i < len(s); i++ {
		for seen[s[i]] {
			delete(seen, s[last])
			last += 1
		}

		seen[s[i]] = true
		maxLength = max(maxLength, i - last + 1)
	}
	return maxLength
}
