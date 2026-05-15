package main

import "fmt"

func ValidateBanner(banner map[rune][]string) error {
	if banner == nil {
		return fmt.Errorf("banner is nil")
	}

	if len(banner) != 95 {
		return fmt.Errorf("banner has %d entrie, expected 95", len(banner))

	}

	for r := rune(32); r <= 126; r++ {

		art, ok := banner[r]
		if !ok {
			return fmt.Errorf("missing character: %q (ascii %d)", r, r)
		}

		if len(art) != 8 {
			return fmt.Errorf("character %q has %d lines, expected 8", r, len(art))
		}

	}
	return nil
}
