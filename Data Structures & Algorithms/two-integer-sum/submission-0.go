func twoSum(nums []int, target int) []int {
    	m := make(map[int]int, len(nums))
	values := make([]int, 2)

	for i, num := range nums {
		difference := target - num

		if v, ok := m[difference]; ok {
			values[0] = v
			values[1] = i
			return values
		}

		m[num] = i
	}

	return values
}
