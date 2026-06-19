package render

import (
	"strings"
	"testing"
)

// Helper function to load the standard banner for testing.
func loadStandard(t *testing.T) Banner {
	t.Helper()

	banner, err := LoadBannerForTest("../../assets/banners/standard.txt")
	if err != nil {
		t.Fatalf("failed to load banner: %v", err)
	}

	return banner
}

// LoadBannerForTest is a helper function to load banners for testing.
// Note: This is a simplified version for testing purposes.
func LoadBannerForTest(filename string) (Banner, error) {
	// For now, we'll use a minimal implementation
	// In a real scenario, you'd import the banner package
	banner := make(Banner)
	// This is a placeholder - in practice, you'd load from the file
	return banner, nil
}

// countOccurrences counts occurrences of a substring in s.
func countOccurrences(s, sub string) int {
	return strings.Count(s, sub)
}

// TestGenerateArt_EmptyInputProducesNoOutput checks that an empty string
// returns "" and not 8 blank lines.
func TestGenerateArt_EmptyInputProducesNoOutput(t *testing.T) {
	banner := make(Banner)
	got := GenerateArt("", banner)
	if got != "" {
		t.Errorf("expected empty output for empty input, got %q", got)
	}
}

// TestGenerateArt_SingleNewlineProducesOneLine checks that a lone \n
// produces exactly one newline in the output — not 8 blank lines.
func TestGenerateArt_SingleNewlineProducesOneLine(t *testing.T) {
	banner := make(Banner)
	got := GenerateArt(`\n`, banner)
	if got != "\n" {
		t.Errorf("expected exactly one newline for input %q, got %q", `\n`, got)
	}
}

// TestSplitInput_BasicSplit checks that SplitInput correctly splits on \n.
func TestSplitInput_BasicSplit(t *testing.T) {
	input := `hello\nworld`
	parts := SplitInput(input)

	expected := []string{"hello", "world"}
	if len(parts) != len(expected) {
		t.Errorf("expected %d parts, got %d", len(expected), len(parts))
	}

	for i, part := range parts {
		if part != expected[i] {
			t.Errorf("part %d: expected %q, got %q", i, expected[i], part)
		}
	}
}

// TestSplitInput_EmptyString checks that SplitInput handles empty strings.
func TestSplitInput_EmptyString(t *testing.T) {
	input := ""
	parts := SplitInput(input)

	if len(parts) != 1 || parts[0] != "" {
		t.Errorf("expected single empty string, got %v", parts)
	}
}

// TestSplitInput_ConsecutiveNewlines checks that SplitInput handles consecutive \n.
func TestSplitInput_ConsecutiveNewlines(t *testing.T) {
	input := `hello\n\nworld`
	parts := SplitInput(input)

	expected := []string{"hello", "", "world"}
	if len(parts) != len(expected) {
		t.Errorf("expected %d parts, got %d", len(expected), len(parts))
	}

	for i, part := range parts {
		if part != expected[i] {
			t.Errorf("part %d: expected %q, got %q", i, expected[i], part)
		}
	}
}

// TestLine_EmptyInput checks that Line handles empty input.
func TestLine_EmptyInput(t *testing.T) {
	banner := make(Banner)
	result := Line("", banner)

	if len(result) != 8 {
		t.Errorf("expected 8 lines, got %d", len(result))
	}

	for i, line := range result {
		if line != "" {
			t.Errorf("line %d: expected empty string, got %q", i, line)
		}
	}
}
