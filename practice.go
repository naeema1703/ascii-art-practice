package main

import (
	"fmt"
)

func main() {
	input := "ummulqulsum"
	for _, ch := range input {
		fmt.Printf("mother=%c name =%q rune=%d\n", ch, ch, ch)
	}
}
