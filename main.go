package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	year, month := parseArgs()

	fmt.Printf("Benevity → Google Drive receipt transfer for %d-%02d\n\n", year, month)

	browser, err := launchBrowser()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error launching browser: %v\n", err)
		os.Exit(1)
	}
	defer browser.MustClose()

	// Phase 1: Download receipts from Benevity.
	downloadDir, files, err := downloadReceipts(browser, year, month)
	if downloadDir != "" {
		defer os.RemoveAll(downloadDir)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error downloading receipts: %v\n", err)
		os.Exit(1)
	}
	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "Error: no receipts found for %d-%02d\n", year, month)
		os.Exit(1)
	}

	// Phase 2: Copy to the mounted Google Drive folder.
	if err := copyToGoogleDrive(files, year, month); err != nil {
		fmt.Fprintf(os.Stderr, "Error copying to Google Drive: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\nDone!")
}

// parseArgs parses an optional YYYY-MM argument, defaulting to the current month.
func parseArgs() (int, time.Month) {
	now := time.Now()

	if len(os.Args) < 2 {
		return now.Year(), now.Month()
	}

	arg := os.Args[1]
	if arg == "-h" || arg == "--help" {
		fmt.Println("Usage: benevity-to-gdrive [YYYY-MM]")
		fmt.Println()
		fmt.Println("Downloads donation receipts from Benevity and copies them to Google Drive.")
		fmt.Println("If no date is specified, the current year and month are used.")
		os.Exit(0)
	}

	parts := strings.SplitN(arg, "-", 2)
	if len(parts) != 2 {
		fmt.Fprintf(os.Stderr, "Invalid date format: %q (expected YYYY-MM)\n", arg)
		os.Exit(1)
	}

	y, err := strconv.Atoi(parts[0])
	if err != nil || y < 2000 || y > 2100 {
		fmt.Fprintf(os.Stderr, "Invalid year: %q\n", parts[0])
		os.Exit(1)
	}

	m, err := strconv.Atoi(parts[1])
	if err != nil || m < 1 || m > 12 {
		fmt.Fprintf(os.Stderr, "Invalid month: %q\n", parts[1])
		os.Exit(1)
	}

	return y, time.Month(m)
}
