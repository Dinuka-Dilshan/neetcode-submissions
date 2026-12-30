func isPalindrome(s string) bool {

	str := make([]rune, 0, len(s))

	for _, char := range s {

		if (char >= '0' && char <= '9') || (char >= 'a' && char <= 'z') {
			str = append(str, char)
		}

		if char >= 'A' && char <= 'Z' {
			str = append(str, char+32)
		}
	}

	start := 0
	end := len(str) - 1

	for start <= end {
		if str[start] != str[end] {
			return false
		}

		start++
		end--

	}

	return true
}