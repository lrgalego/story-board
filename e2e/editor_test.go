//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

// The editor's persistence is package-global server state (in-memory), so
// these tests are self-contained: each writes its own sentinel, asserts
// only on that, and never depends on the default content — they pass in
// any order.
//
// Do NOT add t.Parallel() to this file (or to the suite without excluding
// it): these are the only tests that mutate shared server state, and two
// running concurrently would clobber each other's sentinels.

func TestEditorSavesOnBlur(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "content-editable")

	editor := pg.Locator("#demo-editor")
	must(t, editor.Click())
	must(t, pg.Keyboard().Press("ControlOrMeta+a"))
	must(t, pg.Keyboard().Press("Delete"))
	must(t, editor.PressSequentially("first sentinel note"))
	// Blur commits: htmx posts, server responds with the OOB status.
	must(t, pg.Locator("body").Click())
	settle(t, pg)

	must(t, expect.Locator(pg.Locator("#editor-status")).ToContainText("Saved"))
	must(t, expect.Locator(pg.Locator("#editor-status")).ToContainText("3 words"))
}

func TestEditorPersistsAcrossReload(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "content-editable")

	editor := pg.Locator("#demo-editor")
	must(t, editor.Click())
	must(t, pg.Keyboard().Press("ControlOrMeta+a"))
	must(t, pg.Keyboard().Press("Delete"))
	must(t, editor.PressSequentially("persisted across reload"))
	must(t, pg.Locator("body").Click())
	settle(t, pg)
	must(t, expect.Locator(pg.Locator("#editor-status")).ToContainText("Saved"))

	// Reload: the server-persisted content comes back.
	_, err := pg.Reload()
	must(t, err)
	must(t, expect.Locator(pg.Locator("#demo-editor")).ToContainText("persisted across reload"))
}

func TestEditorBoldSurvivesSanitizeAndReload(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "content-editable")

	editor := pg.Locator("#demo-editor")
	must(t, editor.Click())
	must(t, pg.Keyboard().Press("ControlOrMeta+a"))
	must(t, pg.Keyboard().Press("Delete"))
	must(t, editor.PressSequentially("bold word"))

	// Select all and bold via the toolbar.
	must(t, pg.Keyboard().Press("ControlOrMeta+a"))
	must(t, pg.Locator(".editor__toolbar").GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Bold"}).Click())
	must(t, pg.Locator("body").Click())
	settle(t, pg)

	// The sanitizer keeps <b>; reload proves it round-tripped the server.
	_, err := pg.Reload()
	must(t, err)
	must(t, expect.Locator(pg.Locator("#demo-editor b")).ToContainText("bold word"))

	// Restore neutral content so a re-run starts clean.
	editor = pg.Locator("#demo-editor")
	must(t, editor.Click())
	must(t, pg.Keyboard().Press("ControlOrMeta+a"))
	must(t, pg.Keyboard().Press("Delete"))
	must(t, editor.PressSequentially("editor content"))
	must(t, pg.Locator("body").Click())
	settle(t, pg)
}
