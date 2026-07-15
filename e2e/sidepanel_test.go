//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

func TestSidePanelOpensRight(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "side-panel")
	hxClick(t, pg, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Open right"}))

	panel := pg.Locator("#panel-root .side-panel__panel")
	must(t, expect.Locator(panel).ToBeVisible())
	must(t, expect.Locator(panel).ToContainText("Notification settings"))
	must(t, expect.Locator(panel).Not().ToHaveClass("side-panel__panel side-panel__panel--left"))

	// Close button empties the slot.
	hxClick(t, pg, panel.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Close"}))
	must(t, expect.Locator(pg.Locator("#panel-root .side-panel__panel")).ToHaveCount(0))
}

func TestSidePanelOpensLeft(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "side-panel")
	hxClick(t, pg, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Open left"}))

	panel := pg.Locator("#panel-root .side-panel__panel")
	must(t, expect.Locator(panel).ToBeVisible())
	must(t, expect.Locator(panel).ToHaveClass("side-panel__panel side-panel__panel--left"))
}

func TestSidePanelEscapeCloses(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "side-panel")
	hxClick(t, pg, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Open right"}))
	must(t, expect.Locator(pg.Locator("#panel-root .side-panel__panel")).ToBeVisible())

	escapeToClose(t, pg, "#panel-root .side-panel__panel")
}
