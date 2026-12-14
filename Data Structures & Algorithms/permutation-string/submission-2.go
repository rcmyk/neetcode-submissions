func checkInclusion(s1 string, s2 string) bool {
	if len(s1) > len(s2) {
		return false
	}

	var s1freq, s2freq [26]int
	for i := range s1 {
		s1freq[s1[i]-'a']++
		s2freq[s2[i]-'a']++
	}

	// We'll move a fixed sized window over s2
	// the window size is of len(s1)
	// each time we move we'll calculate the freq and check against
	// if matches then fine, otherwise nope
	for lo, hi := 0, len(s1); hi < len(s2); hi, lo = hi + 1, lo + 1 {
		// comp
		if s1freq == s2freq {
			return true
		}
		s2freq[s2[hi]-'a']++
		s2freq[s2[lo]-'a']--
	}
	return s1freq == s2freq
}
