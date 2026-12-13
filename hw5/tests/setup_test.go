package tests

import (
	"hw5/config"

	"github.com/mxschmitt/playwright-go"
	"github.com/ozontech/allure-go/pkg/framework/provider"
)

func setup(t provider.T) playwright.Page {
	t.Helper()

	pw, err := playwright.Run()
	if err != nil {
		t.Fatalf("Failed to start Playwright: %v", err)
	}

	t.Cleanup(func() {
		_ = pw.Stop()
	})

	browser, err := pw.Chromium.Launch(
		playwright.BrowserTypeLaunchOptions{
			Headless: playwright.Bool(config.Headless),
		},
	)
	if err != nil {
		t.Fatalf("Failed to launch browser: %v", err)
	}

	t.Cleanup(func() {
		_ = browser.Close()
	})

	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("Failed to create page: %v", err)
	}

	page.SetDefaultTimeout(config.Timeout)

	return page
}
