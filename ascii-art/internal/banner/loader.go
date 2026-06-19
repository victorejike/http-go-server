package banner
// Package banner provides functionality for loading and managing ASCII art banne

import (
	"fmt"
	"os"
	"strings"
)

// Banner represents a map of runes to their ASCII art representations.

type Banner map[rune][]string


func LoadBanner(filename string) (Banner, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("error reading %q banner: %w", filename, err)
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("empty banner file")
	}

	lines := strings.Split(string(data), "\n")
	banner := make(Banner)

	// Standard ASCII printable characters range from 32 to 126
	const (
		asciiStart = 32
		asciiEnd   = 126
		lineHeight = 8
		blockSize  = 9 // 1 header line + 8 content lines
	)

	for ascii := asciiStart; ascii <= asciiEnd; ascii++ {
		start := (ascii-asciiStart)*blockSize + 1
		end := start + lineHeight

		if end > len(lines) {
			return nil, fmt.Errorf("invalid banner content: incomplete character data for ASCII %d", ascii)
		}

		banner[rune(ascii)] = lines[start:end]
	}

	return banner, nil
}
