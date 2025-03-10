package game

import (
	"fmt"
	"strings"
)

func ParseTetromino(s string) (Tetromino, error) {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) != 4 {
		return Tetromino{}, fmt.Errorf("invalid tetromino format")
	}
	grid := make([][]rune, 4)
	for i := 0; i < 4; i++ {
		if len(lines[i]) != 4 {
			return Tetromino{}, fmt.Errorf("invalid line length")
		}
		grid[i] = []rune(lines[i])
	}

	minRow, maxRow := 4, -1
	minCol, maxCol := 4, -1
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if grid[i][j] == '#' {
				if i < minRow {
					minRow = i
				}
				if i > maxRow {
					maxRow = i
				}
				if j < minCol {
					minCol = j
				}
				if j > maxCol {
					maxCol = j
				}
			}
		}
	}
	if maxRow == -1 || maxCol == -1 {
		return Tetromino{}, fmt.Errorf("no '#' found")
	}
	height := maxRow - minRow + 1
	width := maxCol - minCol + 1
	shape := make([][]rune, height)
	for i := 0; i < height; i++ {
		shape[i] = make([]rune, width)
		for j := 0; j < width; j++ {
			cell := grid[minRow+i][minCol+j]
			if cell == '#' {
				shape[i][j] = '#'
			} else {
				shape[i][j] = '.'
			}
		}
	}
	return Tetromino{
		shape:  shape,
		width:  width,
		height: height,
	}, nil
}
