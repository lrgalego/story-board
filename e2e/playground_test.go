//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

const bvID = "button/variants" // pilot example driven throughout

func TestPlaygroundEditAndRun(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "button")

	preview := runSnippet(t, pg, bvID,
		`@components.Badge(components.BadgeSuccess, nil) { mounted }`)
	must(t, expect.Locator(preview.Locator(".badge--success")).ToHaveText("mounted"))
}

func TestPlaygroundTabSwitchPreservesEdits(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "button")
	section := pg.Locator("#" + pgID(bvID))

	hxClick(t, pg, section.GetByRole("tab", playwright.LocatorGetByRoleOptions{Name: "Code"}))
	ta := pg.Locator("#" + pgID(bvID) + "-src")
	must(t, ta.Fill(`@components.Button(components.ButtonProps{}) { kept }`))

	// Code -> Preview -> Code: the edit must survive both hops.
	hxClick(t, pg, section.GetByRole("tab", playwright.LocatorGetByRoleOptions{Name: "Preview"}))
	must(t, expect.Locator(section.Locator(".playground__preview .btn")).ToHaveText("kept"))
	hxClick(t, pg, section.GetByRole("tab", playwright.LocatorGetByRoleOptions{Name: "Code"}))
	must(t, expect.Locator(pg.Locator("#"+pgID(bvID)+"-src")).ToHaveValue(`@components.Button(components.ButtonProps{}) { kept }`))
}

func TestPlaygroundKeyboardRun(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "button")
	section := pg.Locator("#" + pgID(bvID))

	hxClick(t, pg, section.GetByRole("tab", playwright.LocatorGetByRoleOptions{Name: "Code"}))
	ta := pg.Locator("#" + pgID(bvID) + "-src")
	must(t, ta.Fill(`@components.Button(components.ButtonProps{}) { via keyboard }`))
	must(t, ta.Press("ControlOrMeta+Enter"))
	must(t, expect.Locator(section.Locator(".playground__preview .btn")).ToHaveText("via keyboard"))
}

func TestPlaygroundErrorPanel(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "button")

	preview := runSnippet(t, pg, bvID, `@components.Buttn(components.ButtonProps{})`)
	errPanel := preview.Locator(".playground__error")
	must(t, expect.Locator(errPanel).ToBeVisible())
	must(t, expect.Locator(errPanel).ToContainText("did you mean @components.Button?"))
	must(t, expect.Locator(errPanel).ToContainText("line 1"))

	// The broken source is preserved for fixing.
	section := pg.Locator("#" + pgID(bvID))
	hxClick(t, pg, section.GetByRole("tab", playwright.LocatorGetByRoleOptions{Name: "Code"}))
	must(t, expect.Locator(pg.Locator("#"+pgID(bvID)+"-src")).ToHaveValue(`@components.Buttn(components.ButtonProps{})`))
}

func TestPlaygroundResetOnlyWhenModified(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "button")
	section := pg.Locator("#" + pgID(bvID))
	reset := section.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Reset"})

	// Pristine: Code tab shows no Reset.
	hxClick(t, pg, section.GetByRole("tab", playwright.LocatorGetByRoleOptions{Name: "Code"}))
	must(t, expect.Locator(pg.Locator("#"+pgID(bvID)+"-src")).ToBeVisible())
	must(t, expect.Locator(reset).ToHaveCount(0))

	// Modify + Run, return to Code: Reset appears and restores default.
	runSnippet(t, pg, bvID, `@components.Button(components.ButtonProps{}) { changed }`)
	hxClick(t, pg, section.GetByRole("tab", playwright.LocatorGetByRoleOptions{Name: "Code"}))
	must(t, expect.Locator(reset).ToBeVisible())
	hxClick(t, pg, reset)
	must(t, expect.Locator(section.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Reset"})).ToHaveCount(0))
	must(t, expect.Locator(pg.Locator("#"+pgID(bvID)+"-src")).ToContainText("ButtonSecondary"))
}
