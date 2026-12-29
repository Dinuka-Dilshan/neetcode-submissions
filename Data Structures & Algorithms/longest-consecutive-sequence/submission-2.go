func longestConsecutive(nums []int) int {

	numMap := make(map[int]bool, len(nums))

	for _, num := range nums {
		numMap[num] = true
	}

	max := 0

	for num := range numMap {

		if numMap[num-1] {
			continue
		}

		curr := num
		currMax := 0

		for {
			if numMap[curr] {
				curr++
				currMax++
			} else {
				break
			}
		}

		if currMax > max {
			max = currMax
		}
	}

	return max

}