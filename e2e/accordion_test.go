//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

func accordionItem(pg playwright.Page, title string) playwright.Locator {
	return pg.Locator("#demo-accordion .accordion__item").Filter(playwright.LocatorFilterOptions{
		Has: pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: title}),
	})
}

func TestAccordionTogglesViaServerState(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "accordion")

	item := accordionItem(pg, "Is the open state on the server?")
	must(t, expect.Locator(item).Not().ToHaveClass("accordion__item accordion__item--open"))

	hxClick(t, pg, item.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Is the open state on the server?"}))
	must(t, expect.Locator(item).ToHaveClass("accordion__item accordion__item--open"))
	must(t, expect.Locator(item.Locator(".accordion__content")).ToBeVisible())

	// Toggling again closes it.
	hxClick(t, pg, item.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Is the open state on the server?"}))
	must(t, expect.Locator(item).Not().ToHaveClass("accordion__item accordion__item--open"))
}

func TestAccordionMultipleOpen(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "accordion")

	hxClick(t, pg, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Is the open state on the server?"}))
	hxClick(t, pg, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Is it accessible?"}))
	must(t, expect.Locator(pg.Locator("#demo-accordion .accordion__item--open")).ToHaveCount(2))
}

func TestAccordionDeepLinkPreExpands(t *testing.T) {
	pg := desktop(t)
	_, err := pg.Goto(baseURL + "/demos/accordion?open=item-2")
	must(t, err)
	must(t, expect.Locator(pg.Locator("#demo-accordion .accordion__item--open")).ToHaveCount(1))
	must(t, expect.Locator(pg.Locator("#demo-accordion .accordion__item--open")).ToContainText("multiple open"))
}
