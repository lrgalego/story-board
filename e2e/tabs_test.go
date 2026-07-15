//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

func TestTabsSwitchSwapsPanel(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "tabs")

	tabs := pg.Locator("#demo-tabs")
	hxClick(t, pg, tabs.GetByRole("tab", playwright.LocatorGetByRoleOptions{Name: "Password"}))
	must(t, expect.Locator(pg.Locator("#demo-tabs .tabs__panel")).ToContainText("password"))
	must(t, expect.Locator(pg.Locator("#demo-tabs .tabs__trigger--active")).ToHaveText("Password"))
}

// The gallery example runs with PushURL off (it must not rewrite the docs
// page URL). Mount a PushURL:true variant to verify the pushed URL.
func TestTabsPushURL(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "tabs")
	preview := runSnippet(t, pg, "tabs/basic", `// push url on
@components.Tabs(components.TabsProps{
	ID: "pu-tabs", Active: "account",
	Tabs: []components.Tab{{Value: "account", Label: "Account"}, {Value: "team", Label: "Team"}},
	URL: "/demos/tabs", PushURL: true,
}) { start }`)
	hxClick(t, pg, preview.GetByRole("tab", playwright.LocatorGetByRoleOptions{Name: "Team"}))
	must(t, expect.Page(pg).ToHaveURL(baseURL+"/demos/tabs?tab=team"))
}

func TestTabsDeepLinkRendersActive(t *testing.T) {
	pg := desktop(t)
	_, err := pg.Goto(baseURL + "/demos/tabs?tab=team")
	must(t, err)
	must(t, expect.Locator(pg.Locator("#demo-tabs .tabs__trigger--active")).ToHaveText("Team"))
	must(t, expect.Locator(pg.Locator("#demo-tabs .tabs__panel")).ToContainText("teammates"))
}

func TestTabPanelDesktopStrip(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "tab-panel")
	nav := pg.Locator("#demo-tabpanel .tabpanel__nav")
	must(t, expect.Locator(nav).ToBeVisible())

	// Desktop: the nav strip sits at the top of the panel, not pinned to
	// the viewport bottom.
	box, err := nav.BoundingBox()
	must(t, err)
	if box.Y > float64(desktopH)/2 {
		t.Fatalf("desktop tab strip is low (y=%.0f), expected near the top", box.Y)
	}
}

func TestTabPanelMobileFloatingMenu(t *testing.T) {
	pg := mobile(t)
	openComponent(t, pg, "tab-panel")
	nav := pg.Locator("#demo-tabpanel .tabpanel__nav")
	must(t, expect.Locator(nav).ToBeVisible())

	// Mobile: the nav is a floating menu pinned near the viewport bottom.
	box, err := nav.BoundingBox()
	must(t, err)
	if bottom := box.Y + box.Height; bottom < float64(mobileH)*0.6 {
		t.Fatalf("mobile tab menu not near bottom (bottom=%.0f of %d)", bottom, mobileH)
	}

	// It still drives server state.
	hxClick(t, pg, nav.GetByRole("tab", playwright.LocatorGetByRoleOptions{Name: "Reports"}))
	must(t, expect.Locator(pg.Locator("#demo-tabpanel .tabpanel__panel")).ToContainText("report"))
}
