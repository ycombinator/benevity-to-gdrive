package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

const (
	benevityBase       = "https://elastic-cares.benevity.org"
	benevityReceiptURL = benevityBase + "/user/539/donation-receipt-list"
	loginTimeout       = 5 * time.Minute
)

// downloadReceipts logs into Benevity, navigates to the receipt list, and
// downloads all receipt PDFs for the given year/month. Returns the directory
// containing the downloaded files and their paths.
func downloadReceipts(browser *rod.Browser, year int, month time.Month) (string, []string, error) {
	downloadDir, err := os.MkdirTemp("", "benevity-receipts-*")
	if err != nil {
		return "", nil, fmt.Errorf("create temp dir: %w", err)
	}

	// Configure browser to download PDFs instead of opening them.
	_ = proto.BrowserSetDownloadBehavior{
		Behavior:     proto.BrowserSetDownloadBehaviorBehaviorAllowAndName,
		DownloadPath: downloadDir,
	}.Call(browser)

	page, err := browser.Page(proto.TargetCreateTarget{URL: benevityBase})
	if err != nil {
		return "", nil, fmt.Errorf("open benevity: %w", err)
	}

	// Check if we need to log in.
	page.MustWaitStable()
	info, _ := page.Info()
	if !strings.Contains(info.URL, "elastic-cares.benevity.org") ||
		strings.Contains(info.URL, "login") ||
		strings.Contains(info.URL, "okta") ||
		strings.Contains(info.URL, "auth") {
		fmt.Println("\n🔐 Please log in to Benevity in the browser window.")
		fmt.Println("   Waiting up to 5 minutes...")
		if err := waitForURL(page, "elastic-cares.benevity.org", loginTimeout); err != nil {
			return "", nil, fmt.Errorf("benevity login: %w", err)
		}
	}

	fmt.Println("✓ Logged in to Benevity.")

	// Navigate to receipt list. ERR_ABORTED is expected when the server
	// redirects mid-navigation (e.g. SSO); the page still lands correctly.
	if err := page.Navigate(benevityReceiptURL); err != nil && !strings.Contains(err.Error(), "ERR_ABORTED") {
		return "", nil, fmt.Errorf("navigate to receipt list: %w", err)
	}
	page.MustWaitStable()
	fmt.Println("  Navigated to receipt list.")

	// Wait for the receipt table to load.
	time.Sleep(3 * time.Second)
	page.MustWaitStable()

	// The page has a table with columns: Date Issued, Tax Year, Payment Method, Donation Amount, [download link].
	// Each <tr> contains the date in the first <td> as "YYYY-MM-DD" and a download link in the last <td>.
	datePrefix := fmt.Sprintf("%d-%02d-", year, month)
	monthStr := fmt.Sprintf("%d-%02d", year, month)

	rows, err := page.Elements("table.donation-report tbody tr")
	if err != nil || len(rows) == 0 {
		// Fallback: try broader selector.
		rows, err = page.Elements("table tbody tr")
	}
	if err != nil {
		return downloadDir, nil, fmt.Errorf("find receipt table rows: %w", err)
	}

	fmt.Printf("  Found %d total receipt rows.\n", len(rows))

	var downloaded []string
	receiptNum := 0

	for _, row := range rows {
		// Get the row text to check for our target month.
		rowText, err := row.Text()
		if err != nil {
			continue
		}

		if !strings.Contains(rowText, datePrefix) {
			continue
		}

		// Find the download link in this row.
		link, err := row.Element("a[href*='/receipts/']")
		if err != nil {
			continue
		}

		href, _ := link.Attribute("href")
		if href == nil {
			continue
		}

		receiptNum++
		fmt.Printf("  Downloading receipt %d...\n", receiptNum)

		wait := browser.MustWaitDownload()
		link.MustClick()
		data := wait()

		filename := fmt.Sprintf("Receipt (%d).pdf", receiptNum)
		filePath := filepath.Join(downloadDir, filename)
		if err := os.WriteFile(filePath, data, 0644); err != nil {
			fmt.Printf("  ⚠ Failed to write %s: %v\n", filename, err)
			continue
		}
		downloaded = append(downloaded, filePath)
		fmt.Printf("  ✓ Saved %s (%d bytes)\n", filename, len(data))

		// Small delay between downloads.
		time.Sleep(500 * time.Millisecond)
	}

	if len(downloaded) == 0 {
		return downloadDir, nil, fmt.Errorf("no receipts found for %s", monthStr)
	}

	fmt.Printf("\n  ✓ Downloaded %d receipt(s) for %s\n", len(downloaded), monthStr)
	return downloadDir, downloaded, nil
}
