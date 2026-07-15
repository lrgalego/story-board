//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

func themeCookie(t *testing.T, pg playwright.Page) string {
	t.Helper()
	cookies, err := pg.Context().Cookies()
	must(t, err)
	for _, c := range cookies {
		if c.Name == "theme" {
			return c.Value
		}
	}
	return ""
}

func TestThemeToggle(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "button")

	html := pg.Locator("html")
	must(t, expect.Locator(html).Not().ToHaveClass(hasClass("dark")))

	must(t, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Toggle dark mode"}).Click())
	// HX-Refresh triggers a full reload with the cookie applied.
	must(t, expect.Locator(pg.Locator("html")).ToHaveClass(hasClass("dark")))
	if got := themeCookie(t, pg); got != "dark" {
		t.Fatalf("theme cookie = %q, want dark", got)
	}

	// Toggle back.
	must(t, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Toggle dark mode"}).Click())
	must(t, expect.Locator(pg.Locator("html")).Not().ToHaveClass(hasClass("dark")))
}

func TestThemePersistsAcrossNavigation(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "button")
	must(t, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Toggle dark mode"}).Click())
	must(t, expect.Locator(pg.Locator("html")).ToHaveClass(hasClass("dark")))

	openComponent(t, pg, "badge")
	must(t, expect.Locator(pg.Locator("html")).ToHaveClass(hasClass("dark")))
}
