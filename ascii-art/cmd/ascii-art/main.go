package main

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
	defaultBanner = "standard"
)

func main() {
	bannerFlag := flag.String("banner", defaultBanner, "banner type: standard, shadow, or thinkertoy")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: ascii-art [--banner=standard|shadow|thinkertoy] <text>")
		os.Exit(1)
	}

	if err := validate.ValidateInput(args[0]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	bannerData, err := banner.LoadBanner(filepath.Join("assets/banners", *bannerFlag+".txt"))
	if err != nil {
		log.Fatalf("Failed to load banner: %v\n", err)
	}

	fmt.Print(render.GenerateArt(args[0], bannerData))
}
