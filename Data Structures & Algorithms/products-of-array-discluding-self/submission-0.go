func productExceptSelf(nums []int) []int {
	suffix := make([]int, len(nums))

	right := 1

	for i, num := range slices.Backward(nums) {
		suffix[i] = right
		right = right * num
	}

	prefix := 1

	for i, num := range nums {
		suffix[i] = prefix * suffix[i]
		prefix = prefix * num

	}

	return suffix
}
