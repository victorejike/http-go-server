package validate

import (
	"testing"
)

// TestValidateInput_ValidStrings checks that fully valid inputs return no error.
func TestValidateInput_ValidStrings(t *testing.T) {
	valid := []string{
		"Hello",
		"hello world",
		"Hello, World!",
		"1234567890",
		"~`!@#$%^&*()-_=+[]{}|;':\",./<>?",
		" ",
		"",
	}

	for _, s := range valid {
		err := ValidateInput(s)
		if err != nil {
			t.Errorf("ValidateInput(%q): unexpected error %v", s, err)
		}
	}
}

// TestValidateInput_InvalidCharacters checks that each non-ASCII or
// below-32 character is caught.
func TestValidateInput_InvalidCharacters(t *testing.T) {
	cases := []struct {
		input string
		name  string
	}{
		{"héllo", "accented e"},
		{"naïve", "accented i"},
		{"café", "accented e"},
		{"こんにちは", "Japanese"},
		{"\x01hello", "ASCII 1"},
		{"\x00", "ASCII 0"},
		{"\x1F", "ASCII 31"},
		{"hello\x7F", "ASCII 127"},
		{"😀", "emoji"},
	}

	for _, tc := range cases {
		err := ValidateInput(tc.input)
		if err == nil {
			t.Errorf("ValidateInput(%q [%s]): expected error, got nil", tc.input, tc.name)
		}
	}
}

// TestValidateInput_BoundaryASCII32And126 checks that ASCII codes 32 (space)
// and 126 (~) are accepted — they are the inclusive edges of the valid range.
func TestValidateInput_BoundaryASCII32And126(t *testing.T) {
	boundaries := []rune{32, 126}

	for _, code := range boundaries {
		err := ValidateInput(string(code))
		if err != nil {
			t.Errorf("ASCII %d (%q) should be valid, got error: %v", code, code, err)
		}
	}
}

// TestValidateInput_BoundaryASCII31And127 checks that ASCII codes 31 and 127
// are rejected — they sit just outside the valid range.
func TestValidateInput_BoundaryASCII31And127(t *testing.T) {
	for _, code := range []rune{31, 127} {
		err := ValidateInput(string(code))
		if err == nil {
			t.Errorf("ASCII %d should be invalid, but got no error", code)
		}
	}
}

// TestValidateInput_ValidPrefixBeforeInvalid checks that even if most of the
// string is valid, the function still catches an invalid char.
func TestValidateInput_ValidPrefixBeforeInvalid(t *testing.T) {
	err := ValidateInput("Hello World é")
	if err == nil {
		t.Error("expected error for string with invalid char at end, got nil")
	}
}
