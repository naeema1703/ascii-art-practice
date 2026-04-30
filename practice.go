package main

import (
	"fmt"
)

func main() {
	input := "ummulqulsum"
	for i, ch := range input {
		fmt.Printf("index=%d mother=%c rune=%d\n", i, ch, ch)
	}
}
