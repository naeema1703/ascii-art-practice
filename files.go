package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: go run .")
		return
	}
	input := os.Args[1]


	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("error")
		return
	}
	content := string(data)

	line := strings.Split(string(content), "\n")

	char := input[0]
	index := (int(char) - 32) * 9

	for v := 0; v < 8; v++ {
		fmt.Println(line[index+v])
	
	}
}
