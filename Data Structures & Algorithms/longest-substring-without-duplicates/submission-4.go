func lengthOfLongestSubstring(s string) int {
	chars := make([]byte, 256)
	i, j := 0, 0
	result := 0
	sb := []byte(s)	 // s contains only ascii, from the desc
	for j < len(sb) {
		if chars[sb[j]] > 0 {
			// found the repeat, move the i just past the problematic char
			for i < j && sb[i] != sb[j] {
				chars[sb[i]] -= 1
				i++
			}
			chars[sb[i]] -= 1
			i++
		}

		// fmt.Println("i:", i, "j:", j, "res:", j - i + 1)
		result = max(result, j - i + 1)
		chars[sb[j]] += 1
		j++
	}
	return result
}
