//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

func firstBodyCell(pg playwright.Page) playwright.Locator {
	return pg.Locator("#table-demo .table__body .table__row").First().Locator(".table__cell").First()
}

func TestTableSortReorders(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "table")

	// Default sort is name asc → Ada Lovelace first.
	must(t, expect.Locator(firstBodyCell(pg)).ToContainText("Ada"))

	// Sort by email.
	hxClick(t, pg, pg.Locator("#table-demo").GetByRole("link", playwright.LocatorGetByRoleOptions{Name: "Email"}))
	must(t, expect.Page(pg).ToHaveURL(baseURL+"/demos/table?sort=email&dir=asc"))
	must(t, expect.Locator(pg.Locator("#table-demo .table__caption")).ToContainText("sorted by email (asc)"))
}

func TestTableSortDirectionToggles(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "table")

	name := pg.Locator("#table-demo").GetByRole("link", playwright.LocatorGetByRoleOptions{Name: "Name"})
	hxClick(t, pg, name) // asc -> desc
	must(t, expect.Locator(pg.Locator("#table-demo .table__caption")).ToContainText("sorted by name (desc)"))
	must(t, expect.Locator(firstBodyCell(pg)).Not().ToContainText("Ada"))
}

func TestTablePagination(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "table")
	must(t, expect.Locator(pg.Locator("#table-demo .table__caption")).ToContainText("page 1 of 5"))

	hxClick(t, pg, pg.Locator("#table-demo").GetByRole("link", playwright.LocatorGetByRoleOptions{Name: "Next"}))
	must(t, expect.Locator(pg.Locator("#table-demo .table__caption")).ToContainText("page 2 of 5"))
	must(t, expect.Page(pg).ToHaveURL(baseURL+"/demos/table?page=2&sort=name&dir=asc"))
}

func TestTableDeepLink(t *testing.T) {
	pg := desktop(t)
	_, err := pg.Goto(baseURL + "/demos/table?sort=role&dir=desc&page=3")
	must(t, err)
	must(t, expect.Locator(pg.Locator("#table-demo .table__caption")).ToContainText("sorted by role (desc), page 3 of 5"))
}
