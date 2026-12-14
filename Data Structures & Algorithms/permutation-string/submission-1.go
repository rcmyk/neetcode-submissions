func checkInclusion(s1 string, s2 string) bool {
	if len(s1) > len(s2) {
		return false
	}
	s1freq := make([]int, 26)
	s2freq := make([]int, 26)

	for _, c := range s1 {
		s1freq[c-'a']++
	}
	for _, c := range s2[:len(s1)] {
		s2freq[c-'a']++
	}

	lo := 0
	hi := len(s1)

	// We'll move a fixed sized window over s2
	// the window size is of len(s1)
	// each time we move we'll calculate the freq and check against
	// if matches then fine, otherwise nope
	for hi < len(s2) {
		// comp
		if slices.Equal(s1freq, s2freq) {
			return true
		}
		s2freq[s2[hi]-'a']++
		hi++
		s2freq[s2[lo]-'a']--
		lo++
	}
	return slices.Equal(s1freq, s2freq)
}
