func twoSum(nums []int, target int) []int {

	start := 0
	end := len(nums) - 1

	for start < end {

		if nums[start]+nums[end] == target {
			return []int{start + 1, end + 1}
		}

		if nums[start]+nums[end] > target {
			end--
		}

		if nums[start]+nums[end] < target {
			start++
		}

	}

	return []int{}

}
