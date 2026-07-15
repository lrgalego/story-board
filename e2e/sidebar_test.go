//go:build e2e

package e2e

import (
	"regexp"
	"testing"

	"github.com/playwright-community/playwright-go"
)

// Sidebar links hx-include the filter input, so navigation appends the
// current query as ?q=<value> (empty when unfiltered).
func componentURL(slug string) *regexp.Regexp {
	return regexp.MustCompile(`/components/` + slug + `(\?q=.*)?$`)
}

func TestSidebarFilterNarrowsList(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "button")

	links := pg.Locator("#sb-nav .sidebar__link")
	before, err := links.Count()
	must(t, err)

	// The filter debounces (input changed delay:150ms) before the
	// server round trip — auto-waiting assertions ride out both.
	must(t, pg.Locator("#sb-filter").Fill("tab"))
	must(t, expect.Locator(pg.Locator("#sb-nav")).Not().ToContainText("Button"))
	must(t, expect.Locator(pg.Locator("#sb-nav")).ToContainText("Tabs"))
	after, err := links.Count()
	must(t, err)
	if after >= before || after == 0 {
		t.Fatalf("filter did not narrow list: before=%d after=%d", before, after)
	}
}

func TestSidebarScrollPreservedAcrossNavigation(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "button")

	sidebar := pg.Locator(".shell__sidebar")
	_, err := sidebar.Evaluate(`el => { el.scrollTop = el.scrollHeight; }`, nil)
	must(t, err)
	before := evalNumber(t, sidebar, `el => el.scrollTop`)
	if before < 50 {
		t.Skipf("sidebar not scrollable in this viewport (scrollTop=%v)", before)
	}

	// Click a component near the bottom; OOB swaps only #sb-shell, so the
	// scroll container position must survive.
	hxClick(t, pg, pg.Locator("#sb-nav").GetByRole("link", playwright.LocatorGetByRoleOptions{Name: "Pagination"}))
	must(t, expect.Page(pg).ToHaveURL(componentURL("pagination")))
	after := evalNumber(t, pg.Locator(".shell__sidebar"), `el => el.scrollTop`)
	if after != before {
		t.Fatalf("scroll not preserved: before=%v after=%v", before, after)
	}
}

func TestSidebarActiveStateFollowsNavigation(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "button")
	hxClick(t, pg, pg.Locator("#sb-nav").GetByRole("link", playwright.LocatorGetByRoleOptions{Name: "Badge"}))
	must(t, expect.Locator(pg.Locator("#sb-nav .sidebar__link--active")).ToHaveText("Badge"))
}

func TestSidebarMobileMenuOpensAndSelfCloses(t *testing.T) {
	pg := mobile(t)
	openComponent(t, pg, "button")

	// Sidebar hidden until the hamburger opens it. The toggle is a
	// <label> (checkbox disclosure), not a button role.
	must(t, expect.Locator(pg.Locator(".shell__sidebar")).Not().ToBeVisible())
	must(t, pg.Locator(".shell__nav-toggle").Click())
	must(t, expect.Locator(pg.Locator(".shell__sidebar")).ToBeVisible())

	// Selecting an item navigates AND the OOB checkbox reset closes the menu.
	hxClick(t, pg, pg.Locator("#sb-nav").GetByRole("link", playwright.LocatorGetByRoleOptions{Name: "Badge"}))
	must(t, expect.Page(pg).ToHaveURL(componentURL("badge")))
	must(t, expect.Locator(pg.Locator(".shell__sidebar")).Not().ToBeVisible())
}
