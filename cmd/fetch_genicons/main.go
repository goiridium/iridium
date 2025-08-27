// cmd/fetch_genicons/main.go
package main

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

const (
	zipURL     = "https://github.com/lucide-icons/lucide/archive/refs/heads/main.zip"
	licenseURL = "https://raw.githubusercontent.com/lucide-icons/lucide/refs/heads/main/LICENSE"
)

// sanitizeName converts "arrow-right.svg" → "ArrowRight"
func sanitizeName(name string) string {
	name = strings.TrimSuffix(name, ".svg")
	var b strings.Builder
	upperNext := true
	for _, r := range name {
		if r == '-' || r == '_' {
			upperNext = true
			continue
		}
		if upperNext {
			b.WriteRune(unicode.ToUpper(r))
			upperNext = false
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func downloadFile(url, filepath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func main() {
	outDir := "./static/icons"
	tempDir := "./temp"
	zipFile := filepath.Join(tempDir, "lucide.zip")

	// Create directories
	if err := os.MkdirAll(outDir, 0755); err != nil {
		log.Fatalf("cannot create output directory: %v", err)
	}
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		log.Fatalf("cannot create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir) // Clean up temp directory

	log.Println("Downloading Lucide repository archive...")
	if err := downloadFile(zipURL, zipFile); err != nil {
		log.Fatalf("Failed to download zip: %v", err)
	}

	// Download LICENSE.md separately (it's easier than extracting from zip)
	log.Println("Downloading LICENSE.md...")
	if err := downloadFile(licenseURL, filepath.Join(outDir, "LICENSE.md")); err != nil {
		log.Printf("Warning: Failed to download LICENSE.md: %v", err)
	}

	// Open the zip file
	log.Println("Extracting icons from archive...")
	r, err := zip.OpenReader(zipFile)
	if err != nil {
		log.Fatalf("Failed to open zip: %v", err)
	}
	defer r.Close()

	iconCount := 0
	for _, f := range r.File {
		// Look for files in the icons directory
		// Path will be like "lucide-main/icons/arrow-right.svg"
		if !strings.Contains(f.Name, "/icons/") || !strings.HasSuffix(f.Name, ".svg") {
			continue
		}

		// Extract just the filename
		parts := strings.Split(f.Name, "/")
		fileName := parts[len(parts)-1]

		// Open file in zip
		rc, err := f.Open()
		if err != nil {
			log.Printf("Error opening %s in zip: %v", fileName, err)
			continue
		}

		// Read SVG content
		svgData, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			log.Printf("Error reading %s: %v", fileName, err)
			continue
		}

		// Save SVG locally
		svgFile := filepath.Join(outDir, fileName)
		if err := os.WriteFile(svgFile, svgData, 0644); err != nil {
			log.Printf("Failed to save %s: %v", svgFile, err)
			continue
		}

		// Generate Go file with embed
		name := sanitizeName(fileName)
		goFile := filepath.Join(outDir, name+".go")
		goContent := fmt.Sprintf(
			`package icons

import _ "embed"

//go:embed %s
var %s string
`, fileName, name,
		)
		if err := os.WriteFile(goFile, []byte(goContent), 0644); err != nil {
			log.Printf("Failed to write Go file %s: %v", goFile, err)
			continue
		}

		iconCount++
		if iconCount%50 == 0 {
			log.Printf("Processed %d icons...", iconCount)
		}
	}

	fmt.Printf("Successfully generated %d icons in %s\n", iconCount, outDir)
}
