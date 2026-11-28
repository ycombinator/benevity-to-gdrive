package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

const bravePath = "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"

func profileDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".benevity-to-gdrive", "chrome-profile")
}

func launchBrowser() (*rod.Browser, error) {
	dir := profileDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create profile dir: %w", err)
	}

	l := launcher.New().
		Headless(false).
		Devtools(false).
		UserDataDir(dir).
		// Remove automation indicators to avoid bot detection.
		Set("disable-blink-features", "AutomationControlled").
		Delete("enable-automation")

	// Use Brave if available.
	if _, err := os.Stat(bravePath); err == nil {
		l = l.Bin(bravePath)
	}

	u, err := l.Launch()
	if err != nil {
		return nil, fmt.Errorf("launch browser: %w", err)
	}

	browser := rod.New().ControlURL(u).MustConnect()

	// Remove the webdriver property from navigator to further avoid detection.
	pages, err := browser.Pages()
	if err == nil {
		for _, page := range pages {
			_, _ = page.Eval(`() => {
				Object.defineProperty(navigator, 'webdriver', {
					get: () => undefined,
				});
			}`)
		}
	}

	return browser, nil
}

// waitForURL blocks until the page URL contains the target string or timeout expires.
func waitForURL(page *rod.Page, urlContains string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		info, err := page.Info()
		if err == nil && strings.Contains(info.URL, urlContains) {
			return nil
		}
		time.Sleep(1 * time.Second)
	}
	return fmt.Errorf("timed out waiting for URL containing %q", urlContains)
}
