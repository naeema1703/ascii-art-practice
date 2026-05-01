package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("usage: go run . text, banner")
		return
	}

	source := os.Args[1]
	if source == "" {
		return
	}

	banner := os.Args[2]

	var file string
	switch banner {
	case "standard":
		file = "standard.txt"
	case "shadow":
		file = "shadow.txt"
	case "thinkertoy":
		file = "thinkertoy.txt"
		// default:
		// 	fmt.Println("error: reading banner files")
		// 	return
	}

	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Println("error")
		return
	}

	lines := strings.Split(string(data), "\n")

	asciimap := make(map[rune][]string)
	for i := 32; i <= 126; i++ {
		index := (i - 32) * 9
		if index+8 <= len(lines) {
			asciimap[rune(i)] = lines[index : index+8]
		}
	}

	words := strings.Split(source, "\\n")

	for _, word := range words {
		for row := 0; row < 8; row++ {
			for _, ch := range word {
				if val, ok := asciimap[ch]; ok {
					fmt.Print(val[row])
				}
			}
			fmt.Println(banner)
		}
	}
}
