package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fil, err := os.ReadFile("test.txt")
	if err != nil {
		fmt.Println("ERROR")
		return
	}

	x := strings.Split(strings.TrimSpace(string(fil)), "\n")

	if len(x) < 4 || (len(x)+1)%5 != 0 {
		fmt.Println("ERROR")
		return
	}

	for j := 4; j < len(x); j += 5 {
		if x[j] != "" {
			fmt.Println("ERROR")
			return
		}
	}

	for i := 0; i < len(x); i++ {
		if len(x[i]) != 4 && x[i] != "" {
			fmt.Println("ERROR1")
			return
		}
	}
	look := ""
	count := 0
	for i := 0; i < len(x); i++ {
		if (i+1)%5 == 0 {
			if count != 4 {
				fmt.Println("Error")
				return
			}
			chektetris(look)
			look = ""
			count=0
			continue
		}
		for j := 0; j < 4; j++ {
			if x[i][j] == '#' {
				look += "#"
				count++
			} else {
				look += " "
			}
		}
		look += "\n"

	}
	if look != "" {
		if count != 4 {
			fmt.Println("Error")
			return
		}
		chektetris(look)
	}
}
func chektetris(str string){
	x:=0
	h:=""
	for _,v:=range str{
		h+=string(v)
		if v=='#' {
			x++
		}
		if x==4 {
			break
		}
	}
	fmt.Println(h)
}