// Package validate provides input validation for ASCII art generation.
package validate

import "fmt"

// ValidateInput checks if all characters in the input string are supported
// by the ASCII art renderer (printable ASCII characters 32-126).
//
// Parameters:
//   - input: the string to validate
//
// Returns:
//   - error: if any unsupported character is found
func ValidateInput(input string) error {
	const (
		minASCII = 32  // Space character
		maxASCII = 126 // Tilde character
	)

	for _, r := range input {
		if r < minASCII || r > maxASCII {
			return fmt.Errorf("unsupported character: %c (ASCII %d)", r, r)
		}
	}

	return nil
}
