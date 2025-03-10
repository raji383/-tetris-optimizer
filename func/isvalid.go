package game

import "strings"

func IsValidTetromino(s string) bool {
	connections := 0
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := 0; i < len(lines); i++ {
		for j := 0; j < len(lines[i]); j++ {
			if lines[i][j] == '#' {
				if i > 0 && lines[i-1][j] == '#' {
					connections++
				}
				if i < len(lines)-1 && lines[i+1][j] == '#' {
					connections++
				}
				if j > 0 && lines[i][j-1] == '#' {
					connections++
				}
				if j < len(lines[i])-1 && lines[i][j+1] == '#' {
					connections++
				}
			}
		}
	}
	return connections >= 6
}
