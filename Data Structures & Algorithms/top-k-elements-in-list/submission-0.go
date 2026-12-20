func topKFrequent(nums []int, k int) []int {
frequencies := make(map[int]int)

	for _, num := range nums {
		frequencies[num]++
	}

	bucket := make([][]int, len(nums)+1)

	for num, frequency := range frequencies {
		bucket[frequency] = append(bucket[frequency], num)
	}

	topK := make([]int, 0, k)

	for i := len(bucket) - 1; i >= 0; i-- {

		group := bucket[i]
		groupLength := len(group)

		if groupLength != 0 {
			topK = append(topK, group...)
		}

		if len(topK) == k {
			return topK[:k]
		}
	}

	return topK
}
