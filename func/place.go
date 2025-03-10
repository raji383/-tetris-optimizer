package game

type Tetromino struct {
	shape  [][]rune
	width  int
	height int
}

func PlaceTetrominoes(grid [][]rune, tetrominoes []Tetromino, index int) bool {
	if index == len(tetrominoes) {
		return true
	}
	t := tetrominoes[index]
	for i := 0; i <= len(grid)-t.height; i++ {
		for j := 0; j <= len(grid)-t.width; j++ {
			if canPlace(grid, t, i, j) {
				place(grid, t, i, j, rune('A'+index))
				if PlaceTetrominoes(grid, tetrominoes, index+1) {
					return true
				}
				place(grid, t, i, j, '.')
			}
		}
	}
	return false
}

func canPlace(grid [][]rune, t Tetromino, row, col int) bool {
	for i := 0; i < t.height; i++ {
		for j := 0; j < t.width; j++ {
			if t.shape[i][j] == '#' && grid[row+i][col+j] != '.' {
				return false
			}
		}
	}
	return true
}

func place(grid [][]rune, t Tetromino, row, col int, char rune) {
	for i := 0; i < t.height; i++ {
		for j := 0; j < t.width; j++ {
			if t.shape[i][j] == '#' {
				grid[row+i][col+j] = char
			}
		}
	}
}
