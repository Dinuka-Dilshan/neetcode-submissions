func isValidChar(b byte) (byte, bool) {
	if b >= 'A' && b <= 'Z' {
		b = b + 32
	}

	if (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') {
		return b, true
	}

	return b, false
}

func isPalindrome(s string) bool {

	start := 0
	end := len(s) - 1

	for start < end {

		leftChar, isLeftCharValid := isValidChar(s[start])

		if !isLeftCharValid {
			start++
			continue
		}

		rightChar, isRightCharValid := isValidChar(s[end])

		if !isRightCharValid {
			end--
			continue
		}

		if leftChar != rightChar {
			return false
		}

		start++
		end--

	}

	return true
}