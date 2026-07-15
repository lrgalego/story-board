//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

func openDemoDropdown(t *testing.T, pg playwright.Page) playwright.Locator {
	t.Helper()
	openComponent(t, pg, "dropdown")
	must(t, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Open menu"}).Click())
	menu := pg.Locator("#docs-menu")
	must(t, expect.Locator(menu).ToBeVisible())
	return menu
}

func TestDropdownOpens(t *testing.T) {
	pg := desktop(t)
	menu := openDemoDropdown(t, pg)
	must(t, expect.Locator(menu.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Profile"})).ToBeVisible())
}

func TestDropdownEscapeCloses(t *testing.T) {
	pg := desktop(t)
	menu := openDemoDropdown(t, pg)
	must(t, pg.Keyboard().Press("Escape"))
	must(t, expect.Locator(menu).Not().ToBeVisible())
}

func TestDropdownOutsideClickCloses(t *testing.T) {
	pg := desktop(t)
	menu := openDemoDropdown(t, pg)
	// Click far away from the menu (popover light dismiss).
	must(t, pg.Mouse().Click(float64(desktopW-20), float64(desktopH-20)))
	must(t, expect.Locator(menu).Not().ToBeVisible())
}

func TestDropdownItemActionFiresToast(t *testing.T) {
	pg := desktop(t)
	menu := openDemoDropdown(t, pg)
	hxClick(t, pg, menu.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Log out (fires a toast)"}))
	must(t, expect.Locator(pg.Locator("#toast-region .toast").First()).ToContainText("Logged out"))
}

func TestDropdownMobileBottomSheet(t *testing.T) {
	pg := mobile(t)
	menu := openDemoDropdown(t, pg)

	box, err := menu.BoundingBox()
	must(t, err)
	// Bottom sheet: pinned to the bottom edge, full width.
	if bottom := box.Y + box.Height; bottom < float64(mobileH)-2 {
		t.Fatalf("menu bottom = %.0f, want pinned to viewport bottom (%d)", bottom, mobileH)
	}
	if box.Width < float64(mobileW)-2 {
		t.Fatalf("menu width = %.0f, want full viewport width (%d)", box.Width, mobileW)
	}
}
