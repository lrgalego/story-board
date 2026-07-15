//go:build e2e

// Package e2e drives the component gallery with a real browser
// (playwright-go). Run via `make test-e2e`; the plain `go test ./...`
// suite never compiles this package (build tag).
//
// Principles:
//   - No sleeps: every post-htmx assertion is an auto-waiting expect.
//   - Fresh BrowserContext per test: fresh cookies, ReducedMotion on
//     (base.css zeroes animations under it, killing settle races).
//   - Arbitrary component configurations are mounted through the docs
//     playground (fill the Code textarea, click Run) — the gallery
//     itself never grows test-only examples.
package e2e

import (
	"log"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/playwright-community/playwright-go"

	"story-board/internal/server"
)

// hasClass builds a word-boundary regex for ToHaveClass: playwright's
// string form matches the ENTIRE class attribute, which breaks the
// moment a component gains an unrelated class. Always assert presence
// of the one class under test instead.
func hasClass(name string) *regexp.Regexp {
	return regexp.MustCompile(`(^|\s)` + regexp.QuoteMeta(name) + `(\s|$)`)
}

const (
	desktopW, desktopH = 1280, 800
	mobileW, mobileH   = 375, 812
)

var (
	baseURL string
	browser playwright.Browser
	expect  playwright.PlaywrightAssertions
)

func TestMain(m *testing.M) {
	// static/ is served relative to CWD; go test runs in the package
	// dir, so walk up to the module root first.
	if err := os.Chdir(repoRoot()); err != nil {
		log.Fatalf("chdir: %v", err)
	}

	// The default azureedge mirrors were retired; point at the current
	// CDN unless the caller overrides.
	if os.Getenv("PLAYWRIGHT_DOWNLOAD_HOST") == "" {
		os.Setenv("PLAYWRIGHT_DOWNLOAD_HOST", "https://cdn.playwright.dev/dbazure/download/playwright")
	}
	// Idempotent: no-op when the driver and chromium are cached. This
	// fetches BOTH the headless shell (default runs) and full Chromium,
	// which HEADFUL=1 debugging needs — verified working with both.
	if err := playwright.Install(&playwright.RunOptions{Browsers: []string{"chromium"}}); err != nil {
		log.Fatalf("playwright install: %v", err)
	}
	pw, err := playwright.Run()
	if err != nil {
		log.Fatalf("playwright run: %v", err)
	}
	browser, err = pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(os.Getenv("HEADFUL") == ""),
	})
	if err != nil {
		log.Fatalf("chromium launch: %v", err)
	}

	ts := httptest.NewServer(server.New().Handler())
	baseURL = ts.URL
	expect = playwright.NewPlaywrightAssertions(5000)

	code := m.Run()

	ts.Close()
	browser.Close()
	pw.Stop()
	os.Exit(code)
}

func repoRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			log.Fatal("go.mod not found above test dir")
		}
		dir = parent
	}
}

// must fails the test on a non-nil expect/action error.
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// newPage opens a fresh context (fresh cookies) at the given viewport.
func newPage(t *testing.T, w, h int) playwright.Page {
	t.Helper()
	ctx, err := browser.NewContext(playwright.BrowserNewContextOptions{
		Viewport:      &playwright.Size{Width: w, Height: h},
		ReducedMotion: playwright.ReducedMotionReduce,
	})
	must(t, err)
	t.Cleanup(func() { ctx.Close() })
	pg, err := ctx.NewPage()
	must(t, err)
	return pg
}

func desktop(t *testing.T) playwright.Page { return newPage(t, desktopW, desktopH) }
func mobile(t *testing.T) playwright.Page  { return newPage(t, mobileW, mobileH) }

// evalNumber runs a JS expression returning a number; playwright-go may
// hand back int or float64 depending on integrality.
func evalNumber(t *testing.T, loc playwright.Locator, expr string) float64 {
	t.Helper()
	v, err := loc.Evaluate(expr, nil)
	must(t, err)
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	default:
		t.Fatalf("expected a number from %q, got %T", expr, v)
		return 0
	}
}

// openComponent navigates to a gallery page.
func openComponent(t *testing.T, pg playwright.Page, slug string) {
	t.Helper()
	_, err := pg.Goto(baseURL + "/components/" + slug)
	must(t, err)
}

// pgID converts a docs example id ("toast/static") to its playground
// section DOM id ("pg-toast-static").
func pgID(exampleID string) string {
	return "pg-" + strings.ReplaceAll(exampleID, "/", "-")
}

// settle waits until htmx has no request in flight and the browser has
// painted twice. Clicking a control inside freshly-swapped content
// before htmx finishes processing can dispatch the click on a detached
// node, which htmx silently drops — always settle between dependent
// htmx interactions.
//
// LIMITATION: this only sees requests that have already started. For
// DEBOUNCED triggers (the sidebar filter's "input changed delay:150ms",
// the editor's "input delay:1500ms") settle returns during the debounce
// window, before any request exists — assert on the swapped OUTCOME
// (auto-waiting expect on the resulting DOM) instead of settling.
func settle(t *testing.T, pg playwright.Page) {
	t.Helper()
	_, err := pg.WaitForFunction(`() => !document.querySelector('.htmx-request')`, nil)
	must(t, err)
	_, err = pg.Evaluate(`() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))`)
	must(t, err)
}

// hxClick clicks a control that triggers an htmx swap and settles.
func hxClick(t *testing.T, pg playwright.Page, loc playwright.Locator) {
	t.Helper()
	must(t, loc.Click())
	settle(t, pg)
}

// escapeToClose presses Escape until the overlay slot empties. Overlay
// Esc handlers are htmx `keyup[...]  from:body` listeners attached during
// the open swap; a single press can land microseconds before the
// listener is live on a warm browser. Bounded retry mirrors real use
// (nobody closes a modal within one frame of it opening) without a sleep.
func escapeToClose(t *testing.T, pg playwright.Page, slotSelector string) {
	t.Helper()
	loc := pg.Locator(slotSelector)
	for i := 0; i < 12; i++ {
		must(t, pg.Keyboard().Press("Escape"))
		if c, err := loc.Count(); err == nil && c == 0 {
			return
		}
		pg.WaitForTimeout(120)
	}
	must(t, expect.Locator(loc).ToHaveCount(0))
}

// runSnippet mounts an arbitrary snippet through an example's playground:
// switches to the Code tab, replaces the source, clicks Run, and returns
// the preview locator. The page must already be on the example's
// component page.
func runSnippet(t *testing.T, pg playwright.Page, exampleID, src string) playwright.Locator {
	t.Helper()
	section := pg.Locator("#" + pgID(exampleID))
	ta := pg.Locator("#" + pgID(exampleID) + "-src")

	// On the preview tab the src carrier is a hidden input; only click
	// over to the Code tab when the textarea isn't already showing —
	// clicking it redundantly would race two swaps of the section.
	if visible, _ := ta.IsVisible(); !visible {
		hxClick(t, pg, section.GetByRole("tab", playwright.LocatorGetByRoleOptions{Name: "Code"}))
		must(t, expect.Locator(ta).ToBeVisible())
	}
	must(t, ta.Fill(src))
	hxClick(t, pg, section.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Run"}))
	preview := section.Locator(".playground__preview")
	must(t, expect.Locator(preview).ToBeVisible())
	return preview
}
