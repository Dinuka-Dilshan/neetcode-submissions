func isValidSudoku(board [][]byte) bool {

	box := [9][9]bool{}
	row := [9]bool{}
	column := [9]bool{}

	for i := range 9 {
		for j := range 9 {

			// row
			if board[i][j] != '.' {
				value := int(board[i][j] - '0')

				if row[value-1] {
					return false
				}

				row[value-1] = true
			}

			//column
			if board[j][i] != '.' {
				value := int(board[j][i] - '0')

				if column[value-1] {
					return false
				}

				column[value-1] = true
			}

			//box
			boxRow := i / 3
			boxColumn := j / 3
			boxNum := (boxRow * 3) + boxColumn

			if board[i][j] != '.' {

				boxArrIndex := int(board[i][j] - '0' - 1)

				if box[boxNum][boxArrIndex] {
					return false
				}

				box[boxNum][boxArrIndex] = true
			}

		}

		clear(row[:])
		clear(column[:])
	}

	return true

}