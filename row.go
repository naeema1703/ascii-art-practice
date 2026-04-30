package main

import "fmt"

func main() {
	char := []string{
		`    /\     `,
		`   /  \    `,
		`  / /\ \   `,
		` / ____ \  `,
		`/_/    \_\ `,
	}

	for _, line := range char {
		fmt.Println(line)
	}
}
