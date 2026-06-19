package banner

import (
	"testing"
)

// TestLoadBanner_ReturnsCorrectCharCount checks that all 95 printable ASCII
// characters (codes 32–126) are present in the loaded banner map.
func TestLoadBanner_ReturnsCorrectCharCount(t *testing.T) {
	banner, err := LoadBanner("../../assets/banners/standard.txt")
	if err != nil {
		t.Fatalf("unexpected error loading standard.txt: %v", err)
	}

	if len(banner) != 95 {
		t.Errorf("expected 95 characters in banner, got %d", len(banner))
	}
}

// TestLoadBanner_EachCharHasEightLines checks that every character in the
// banner map has exactly 8 art lines.
func TestLoadBanner_EachCharHasEightLines(t *testing.T) {
	banner, err := LoadBanner("../../assets/banners/standard.txt")
	if err != nil {
		t.Fatalf("unexpected error loading standard.txt: %v", err)
	}

	for r, art := range banner {
		if len(art) != 8 {
			t.Errorf("character %q: expected 8 lines, got %d", r, len(art))
		}
	}
}

// TestLoadBanner_AllPrintableASCIIPresent checks every rune from 32 to 126
// individually to make sure none are missing.
func TestLoadBanner_AllPrintableASCIIPresent(t *testing.T) {
	banner, err := LoadBanner("../../assets/banners/standard.txt")
	if err != nil {
		t.Fatalf("unexpected error loading standard.txt: %v", err)
	}

	for code := rune(32); code <= 126; code++ {
		if _, ok := banner[code]; !ok {
			t.Errorf("character %q (ASCII %d) is missing from banner", code, code)
		}
	}
}

// TestLoadBanner_SpaceCharPresent specifically checks the space character
// since it is invisible and students often accidentally skip it.
func TestLoadBanner_SpaceCharPresent(t *testing.T) {
	banner, err := LoadBanner("../../assets/banners/standard.txt")
	if err != nil {
		t.Fatalf("unexpected error loading standard.txt: %v", err)
	}

	art, ok := banner[' ']
	if !ok {
		t.Fatalf("space character not found in banner")
	}

	if len(art) != 8 {
		t.Errorf("space character: expected 8 lines, got %d", len(art))
	}
}

// TestLoadBanner_FileNotFound checks that LoadBanner returns an error
// when the file does not exist.
func TestLoadBanner_FileNotFound(t *testing.T) {
	_, err := LoadBanner("nonexistent.txt")
	if err == nil {
		t.Errorf("expected error for nonexistent file, got nil")
	}
}

// TestLoadBanner_EmptyFile checks that LoadBanner returns an error
// for empty files.
func TestLoadBanner_EmptyFile(t *testing.T) {
	_, err := LoadBanner("../../assets/banners/empty.txt")
	if err == nil {
		t.Errorf("expected error for empty file, got nil")
	}
}
