package main
// Package main is the entry point for the ascii-art command-line application.
// It generates ASCII art text from command-line input using predefined banners.
//
// Usage:
//
//	ascii-art <text>
//
// Example:
//
//	ascii-art "Hello

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"ascii-art/internal/banner"
	"ascii-art/internal/render"
	"ascii-art/internal/validate"
)

const (
	defaultBanner    = "standard"
	bannerFileFormat = "%s.txt"
	bannersDir       = "assets/banners"
)

func main() {
	// Define command-line flags
	bannerFlag := flag.String("banner", defaultBanner, "banner type: standard, shadow, or thinkertoy")
	flag.Parse()

	// Get the input text from arguments
	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Usage: ascii-art [--banner=<type>] <text>\n")
		os.Exit(1)
	}

	input := args[0]

	// Validate input
	if err := validate.ValidateInput(input); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Load the banner file
	bannerPath := filepath.Join(bannersDir, fmt.Sprintf(bannerFileFormat, *bannerFlag))
	bannerData, err := banner.LoadBanner(bannerPath)
	if err != nil {
		log.Fatalf("Failed to load banner: %v\n", err)
	}

	// Generate and output the ASCII art
	output := render.GenerateArt(input, bannerData)
	fmt.Print(output)
}
