//go:build ignore
// +build ignore

package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/mxschmitt/playwright-go"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	endpoint := os.Getenv("BROWSER_CDP_URL")
	if endpoint == "" {
		return errors.New("set BROWSER_CDP_URL to the browser-level CDP WebSocket URL")
	}

	if err := playwright.Install(&playwright.RunOptions{SkipInstallBrowsers: true}); err != nil {
		return fmt.Errorf("install Playwright driver: %w", err)
	}
	pw, err := playwright.Run()
	if err != nil {
		return fmt.Errorf("start Playwright: %w", err)
	}
	defer pw.Stop()

	browser, err := pw.Chromium.ConnectOverCDP(endpoint)
	if err != nil {
		return errors.New("could not attach to Chromium. Check the endpoint and browser availability")
	}
	defer browser.Close()

	context, err := browser.NewContext()
	if err != nil {
		return fmt.Errorf("create context: %w", err)
	}
	defer context.Close()

	page, err := context.NewPage()
	if err != nil {
		return fmt.Errorf("open page: %w", err)
	}
	if err := page.SetContent("<title>Remote Chrome</title><h1>Connected</h1>"); err != nil {
		return fmt.Errorf("set page content: %w", err)
	}
	title, err := page.Title()
	if err != nil {
		return fmt.Errorf("read page title: %w", err)
	}
	fmt.Println(title)
	return nil
}
