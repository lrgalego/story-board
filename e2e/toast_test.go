//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

func TestToastTriggerPrependsNewestFirst(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "toast")

	hxClick(t, pg, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Success toast"}))
	must(t, expect.Locator(pg.Locator("#toast-region .toast")).ToHaveCount(1))
	hxClick(t, pg, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Destructive toast"}))
	must(t, expect.Locator(pg.Locator("#toast-region .toast")).ToHaveCount(2))

	// afterbegin: the newest toast is first.
	first := pg.Locator("#toast-region .toast").First()
	must(t, expect.Locator(first).ToContainText("Build failed"))
	must(t, expect.Locator(first.Locator(".toast__countdown")).ToHaveCount(1))
}

func TestToastCloseButtonDismisses(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "toast")

	hxClick(t, pg, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Success toast"}))
	must(t, expect.Locator(pg.Locator("#toast-region .toast")).ToHaveCount(1))

	hxClick(t, pg, pg.Locator("#toast-region .toast").GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Dismiss"}))
	must(t, expect.Locator(pg.Locator("#toast-region .toast")).ToHaveCount(0))
}

func TestToastAutoDismiss(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "toast")

	// Mount a short-lived toast through the playground instead of
	// waiting out the gallery's 5s default.
	preview := runSnippet(t, pg, "toast/static",
		`@components.Toast(components.ToastProps{Title: "short", DurationSec: 1})`)
	toast := preview.Locator(".toast")
	must(t, expect.Locator(toast).ToBeVisible())

	// The htmx load-delay timer removes it (~1s); allow up to 4s.
	longWait := playwright.NewPlaywrightAssertions(4000)
	must(t, longWait.Locator(toast).ToHaveCount(0))
}

func TestToastVariantIcons(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "toast")

	preview := runSnippet(t, pg, "toast/static",
		`@components.Toast(components.ToastProps{Variant: components.ToastDestructive, Title: "warn", DurationSec: 60})`)
	toast := preview.Locator(".toast")
	must(t, expect.Locator(toast).ToHaveClass(hasClass("toast--destructive")))
	must(t, expect.Locator(toast.Locator(".toast__icon svg")).ToHaveCount(1))
}
