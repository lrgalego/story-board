//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

func openDemoDialog(t *testing.T, pg playwright.Page) playwright.Locator {
	t.Helper()
	openComponent(t, pg, "dialog")
	hxClick(t, pg, pg.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Open dialog"}).First())
	dialog := pg.Locator("#modal-root .dialog__panel")
	must(t, expect.Locator(dialog).ToBeVisible())
	return dialog
}

func TestDialogOpensIntoModalRoot(t *testing.T) {
	pg := desktop(t)
	dialog := openDemoDialog(t, pg)
	must(t, expect.Locator(dialog).ToContainText("New project"))
	must(t, expect.Locator(pg.Locator("#modal-root .dialog__overlay")).ToBeVisible())
}

func TestDialogEscapeCloses(t *testing.T) {
	pg := desktop(t)
	openDemoDialog(t, pg)
	escapeToClose(t, pg, "#modal-root .dialog__panel")
}

func TestDialogOverlayClickCloses(t *testing.T) {
	pg := desktop(t)
	openDemoDialog(t, pg)
	// The overlay covers the viewport; click near a corner, away from the panel.
	must(t, pg.Locator("#modal-root .dialog__overlay").Click(playwright.LocatorClickOptions{
		Position: &playwright.Position{X: 10, Y: 10},
	}))
	must(t, expect.Locator(pg.Locator("#modal-root .dialog__panel")).ToHaveCount(0))
}

func TestDialogOOBValidationInsideModal(t *testing.T) {
	pg := desktop(t)
	dialog := openDemoDialog(t, pg)

	must(t, dialog.Locator("#dlg-name").Fill("Bad Name!"))
	hxClick(t, pg, dialog.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Create"}))

	// Error re-renders the field OOB inside the still-open dialog.
	field := pg.Locator("#dlg-field-name")
	must(t, expect.Locator(field.Locator(".field__error")).ToContainText("lowercase"))
	must(t, expect.Locator(pg.Locator("#modal-root .dialog__panel")).ToBeVisible())
	must(t, expect.Locator(pg.Locator("#dlg-name")).ToHaveValue("Bad Name!"))
}

func TestDialogValidSubmitClosesAndToasts(t *testing.T) {
	pg := desktop(t)
	dialog := openDemoDialog(t, pg)

	must(t, dialog.Locator("#dlg-name").Fill("my-project"))
	hxClick(t, pg, dialog.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Create"}))

	must(t, expect.Locator(pg.Locator("#modal-root .dialog__panel")).ToHaveCount(0))
	toast := pg.Locator("#toast-region .toast").First()
	must(t, expect.Locator(toast).ToContainText("Project created"))
}
