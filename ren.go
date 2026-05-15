package main

import "fmt"

func RenderLine(text string, banner map[rune][]string) ([]string, error) {
	result := make([]string, 8)

	for i := 0; i < 8; i++ {
		for _, ch := range text {
			art, ok := banner[ch]
			if !ok {
				return nil, fmt.Errorf("character %q not found in bannerrrr", ch)
			}
			result[i] += art[i]
		}
	}
	return result, nil
}