package banner

import (
	"fmt"
	"os"
	"strings"
)

type Banner = map[rune][]string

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

	for ascii := ' '; ascii <= '~'; ascii++ {
		start, end := (int(ascii)-' ')*9+1, (int(ascii)-' ')*9+9
		if end > len(lines) {
			return nil, fmt.Errorf("invalid banner content: incomplete character data for ASCII %d", ascii)
		}

		banner[rune(ascii)] = lines[start:end]
	}

	return banner, nil
}
