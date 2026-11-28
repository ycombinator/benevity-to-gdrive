package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const driveBaseDir = "~/Library/CloudStorage/GoogleDrive-ycombinator@gmail.com/My Drive/Sync/Benevity Receipts"

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}

// copyToGoogleDrive copies receipts into the mounted Google Drive folder under
// YYYY/YYYY-MM/. Google Drive for desktop handles uploading them.
func copyToGoogleDrive(files []string, year int, month time.Month) error {
	monthStr := fmt.Sprintf("%d-%02d", year, month)
	targetDir := filepath.Join(expandHome(driveBaseDir), fmt.Sprintf("%d", year), monthStr)

	// Create the target directory if it doesn't exist.
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("create target dir: %w", err)
	}

	// Check for existing files and prompt before overwriting.
	entries, _ := os.ReadDir(targetDir)
	var existingFiles int
	for _, e := range entries {
		if !e.IsDir() {
			existingFiles++
		}
	}
	if existingFiles > 0 {
		fmt.Printf("\n  ⚠ There are already %d file(s) in %s\n", existingFiles, targetDir)
		fmt.Print("  Overwrite? (y/N): ")
		var answer string
		fmt.Scanln(&answer)
		if strings.ToLower(strings.TrimSpace(answer)) != "y" {
			fmt.Println("  Upload cancelled.")
			return nil
		}
	}

	// Copy files to the Google Drive folder.
	fmt.Printf("  Copying %d file(s) to %s\n", len(files), targetDir)
	for _, src := range files {
		filename := filepath.Base(src)
		dst := filepath.Join(targetDir, filename)

		if err := copyFile(src, dst); err != nil {
			fmt.Printf("  ⚠ Failed to copy %s: %v\n", filename, err)
			continue
		}
		fmt.Printf("  ✓ %s\n", filename)
	}

	fmt.Printf("\n✓ Receipts saved to %s\n", targetDir)
	fmt.Println("  Google Drive for desktop will upload them automatically.")
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
