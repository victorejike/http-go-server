package render

import (
	"strings"
)

type Banner = map[rune][]string

func Line(text string, banner Banner) []string {
	result := make([]string, 8)

	for _, r := range text {
		if charLines, ok := banner[r]; ok {
			for i := range result {
				result[i] += charLines[i]
			}
		}
	}

	return result
}

func GenerateArt(input string, banner Banner) string {
	if input == "" {
		return ""
	}

	var result strings.Builder

	for i, part := range SplitInput(input) {
		if part == "" {
			if i > 0 {
				result.WriteByte('\n')
			}
			continue
		}

		for _, line := range Line(part, banner) {
			result.WriteString(line)
			result.WriteByte('\n')
		}
	}

	return result.String()
}

func SplitInput(input string) []string {
	return strings.Split(input, `\n`)
}
