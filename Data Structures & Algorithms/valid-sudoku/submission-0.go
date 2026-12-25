
func isValid(m map[byte]uint8) bool {
	for _, value := range m {
		if value > 1 {
			return false
		}
	}

	return true
}

func isValidSudoku(board [][]byte) bool {

	nums := make(map[byte]uint8, 9)

	for _, row := range board {
		for _, cellValue := range row {
			if cellValue == '.' {
				continue
			}
			nums[cellValue]++
		}

		if !isValid(nums) {
			return false
		}

		clear(nums)
	}

	for i := range 9 {
		for j := range 9 {
			if board[j][i] != '.' {
				nums[board[j][i]]++
			}
		}

		if !isValid(nums) {
			return false
		}

		clear(nums)
	}

	size := 3

	for i := 0; i < 9; i += size {
		for j := 0; j < 9; j += size {

			for x := i; x < i+size; x++ {
				for y := j; y < j+size; y++ {
					if board[x][y] != '.' {
						nums[board[x][y]]++
					}

				}
			}

			if !isValid(nums) {
				return false
			}

			clear(nums)

		}
	}

	return true

}

