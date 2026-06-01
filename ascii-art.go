package main

import (
	"fmt"
	"strings"
	"os"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Println("usage: go run . TEXT BANNER")
		return
	}
	source := os.Args[1]

	banner := "standard"
	if len(os.Args) == 3 {
		banner = os.Args[2]
	}

	file, err := os.ReadFile(banner + ".txt")
	if err != nil {
		fmt.Println("banner not found")
		return
	}
	content := strings.ReplaceAll(string(file), "\r\n", "\n")

	lines := strings.Split(content, "\n")


bannermap := make(map[rune][]string)

for ascii := 32; ascii <= 126; ascii++ {
	start := (ascii - 32) * 9 + 1
	end := start + 8
	bannermap[rune(ascii)] = lines[start : end]
}
	source = strings.ReplaceAll(source, "\\n", "\n")
	part := strings.Split(source, "\n")

	for _, segment := range part {
		if segment == "" {
			fmt.Println()
			continue
		}

		for row := 0; row < 8; row++ {
			for _, ch := range segment {
				fmt.Print(bannermap[ch][row])
			}
		
        fmt.Println()
		}
	}
}



