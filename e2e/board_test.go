//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

func TestBoardDesktopLanesAlwaysOpen(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "board")

	// Every lane body is visible on desktop regardless of the collapse
	// toggle (the toggle is a mobile affordance).
	bodies := pg.Locator("#pg-board-kanban .board__column-body")
	count, err := bodies.Count()
	must(t, err)
	for i := 0; i < count; i++ {
		must(t, expect.Locator(bodies.Nth(i)).ToBeVisible())
	}
}

func TestBoardMobileCollapsedByDefault(t *testing.T) {
	pg := mobile(t)
	openComponent(t, pg, "board")

	board := pg.Locator("#pg-board-kanban .board")
	// "To do" has Open:true in the kanban example → expanded.
	todo := board.Locator(".board__column").Filter(playwright.LocatorFilterOptions{HasText: "To do"})
	must(t, expect.Locator(todo.Locator(".board__column-body")).ToBeVisible())

	// "Done" is collapsed by default (zero value) → body hidden.
	done := board.Locator(".board__column").Filter(playwright.LocatorFilterOptions{HasText: "Done"})
	must(t, expect.Locator(done.Locator(".board__column-body")).Not().ToBeVisible())

	// Tapping its header opens it — pure CSS checkbox, no request.
	must(t, done.Locator(".board__column-label").Click())
	must(t, expect.Locator(done.Locator(".board__column-body")).ToBeVisible())
}

func TestBoardMobileStatusInHeader(t *testing.T) {
	pg := mobile(t)
	openComponent(t, pg, "board")
	review := pg.Locator("#pg-board-kanban .board__column").Filter(playwright.LocatorFilterOptions{HasText: "Review"})
	// Status badge shows in the (collapsed) header.
	must(t, expect.Locator(review.Locator(".board__column-label .badge")).ToContainText("blocked"))
	must(t, expect.Locator(review.Locator(".board__column-body")).Not().ToBeVisible())
}
