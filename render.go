package main

func RenderLine(line string, banner map[rune][]string) []string {
	output := make ([]string, 8)
	for i := 0; i < 8; i++ {
		for _, ch := range line {
			output[i] += banner[ch][i]
		}
	}
	return output
}