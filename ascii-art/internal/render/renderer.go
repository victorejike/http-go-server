package render
// Package render provides ASCII art rendering functionality

import (
	"strings"
)

// Banner represents a map of runes to their ASCII art representations.
type Banner map[rune][]string

func Line(text string, banner Banner) []string {
	const lineHeight = 8

	result := make([]string, lineHeight)

	for _, r := range text {
		if charLines, exists := banner[r]; exists {
			for i := 0; i < lineHeight; i++ {
				result[i] += charLines[i]
			}
		}
	}

	return result
}

// GenerateArt renders the complete ASCII art for the given input.
// It handles multiple lines of input separated by `\n` escape sequences.
//   - string: the complete rendered ASCII art with proper formatting
func GenerateArt(input string, banner Banner) string {
	if input == "" {
		return ""
	}

	// Split input by newline sequences
	parts := SplitInput(input)

	var result strings.Builder

	for i, part := range parts {
		// Handle edge case: two consecutive newlines
		if len(parts) == 2 && parts[0] == "" && parts[1] == "" {
			result.WriteString("\n")
			continue
		}

		if part == "" {
			// Last empty line: write 8 blank lines
			if i == len(parts)-1 {
				for j := 0; j < 8; j++ {
					result.WriteString("\n")
				}
				continue
			}

			// Middle empty lines: write one blank line
			result.WriteString("\n")
			continue
		}

		// Render the non-empty line
		rendered := Line(part, banner)

		for _, line := range rendered {
			result.WriteString(line)
			result.WriteString("\n")
		}
	}

	return result.String()
}


func SplitInput(input string) []string {
	return strings.Split(input, `\n`)
}
