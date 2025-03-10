package main

import (
	"fmt"
	game "game/func"
	"math"
	"os"
	"strings"
)



func main() {
	if len(os.Args) != 2 {
		fmt.Println("ERROR")
		return
	}
	filename := os.Args[1]
	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("ERROR")
		return
	}

	lines := strings.Split(strings.TrimSpace(string(content)), "\n")

	if len(lines) < 4 || (len(lines)+1)%5 != 0 {
		fmt.Println("ERROR")
		return
	}

	for i := 4; i < len(lines); i += 5 {
		if lines[i] != "" {
			fmt.Println("ERROR")
			return
		}
	}

	var tetrominoStrs []string
	for i := 0; i < len(lines); i += 5 {
		if i+3 >= len(lines) {
			fmt.Println("ERROR")
			return
		}
		block := strings.Join(lines[i:i+4], "\n")
		blockLines := strings.Split(block, "\n")
		for _, line := range blockLines {
			if len(line) != 4 {
				fmt.Println("ERROR")
				return
			}
		}

		countHash := 0
		for _, ch := range block {
			if ch == '#' {
				countHash++
			}
		}
		if countHash != 4 {
			fmt.Println("ERROR")
			return
		}
		if !game.IsValidTetromino(block) {
			fmt.Println("ERROR")
			return
		}
		tetrominoStrs = append(tetrominoStrs, block)
	}

	var tetrominoes []game.Tetromino
	for _, ts := range tetrominoStrs {
		t, err := game.ParseTetromino(ts)
		if err != nil {
			fmt.Println("ERROR")
			return
		}
		tetrominoes = append(tetrominoes, t)
	}

	n := len(tetrominoes)
	minSide := int(math.Ceil(math.Sqrt(float64(n * 4))))
	var grid [][]rune

	for size := minSide; ; size++ {
		grid = make([][]rune, size)
		for i := 0; i < size; i++ {
			grid[i] = make([]rune, size)
			for j := 0; j < size; j++ {
				grid[i][j] = '.'
			}
		}
		if game.PlaceTetrominoes(grid, tetrominoes, 0) {
			break
		}
	}

	for _, row := range grid {
		fmt.Println(string(row))
	}
}


