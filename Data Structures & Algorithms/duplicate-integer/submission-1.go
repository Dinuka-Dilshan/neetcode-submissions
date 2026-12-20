func hasDuplicate(nums []int) bool {
    counts := make(map[int]struct{}, len(nums))

	for _, num := range nums {

		if _, isThere := counts[num]; isThere {
			return true
		}

		counts[num] = struct{}{}

	}

	return false
}
