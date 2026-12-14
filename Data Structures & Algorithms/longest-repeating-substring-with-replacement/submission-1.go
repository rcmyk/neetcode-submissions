func characterReplacement(s string, k int) int {
	freq := make([]int, 26) // A..Z mapped to 0, 25
	lo, hi := 0, 0
	result := 0
	for hi < len(s) {
		curr := s[hi]
		freq[curr-'A'] += 1
		windowSize := hi - lo + 1
		maxFreq := slices.Max(freq)

		for lo < hi && windowSize - maxFreq > k {
			freq[s[lo]-'A']--
			lo++
			windowSize = hi - lo + 1
			maxFreq = slices.Max(freq)
		}
		if windowSize - maxFreq <= k {
			result = max(result, windowSize)
		}

		hi += 1
	}
	return result
}
