package main

import (
	"testing"
)

func TestValidateBanner_NilMap(t *testing.T) {
	err := ValidateBanner(nil)
	if err == nil {
		t.Error("expected error for nil map, got nil")
	}
}
func TestValidateBanner_GoodMap(t *testing.T) {
	banner := make(map[rune][]string)
	for r := rune(32); r <= 126; r++ {
		banner[r] = make([]string, 8)
	}
	err := ValidateBanner(banner)
	if err != nil {
		t.Errorf("expected nil for good map, got %v", err)
	}
}

func TestValidateBanner_WrongCount(t *testing.T) {
	banner := make(map[rune][]string)
	banner['A'] = make([]string, 8)
	err := ValidateBanner(banner)
	if err == nil {
		t.Error("expected error for map with wrong count, got nil")
	}
}
func TestValidateBanner_MissingCharacter(t *testing.T) {
	banner := make(map[rune][]string)
	for r := rune(32); r <= 126; r++ {
		banner[r] = make([]string, 8)
	}
	delete(banner, ' ')
	err := ValidateBanner(banner)
	if err == nil {
		t.Error("expected error for missing space, got nil")
	}
}

func TestValidateBanner_WrongLineCount(t *testing.T) {
	banner := make(map[rune][]string)
	for r := rune(32); r <= 126; r++ {
		banner[r] = make([]string, 8)
	}
	banner['A'] = []string{"only", "six", "lines", "here", "not", "eight"}
	err := ValidateBanner(banner)
	if err == nil {
		t.Error("expected error for wrong line count, got nil")
	}
}
