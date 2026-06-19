package validate

import "fmt"

func ValidateInput(input string) error {
	for _, r := range input {
		if r < ' ' || r > '~' {
			return fmt.Errorf("unsupported character: %c (ASCII %d)", r, r)
		}
	}

	return nil
}
