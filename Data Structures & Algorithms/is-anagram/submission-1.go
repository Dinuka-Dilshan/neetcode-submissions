func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	counts := make([]int, 26)

	for i, char := range s {
		counts[char-'a']++
		counts[t[i]-'a']--
	}

	for _, val := range counts {
		if val != 0 {
			return false
		}
	}

	return true
}
