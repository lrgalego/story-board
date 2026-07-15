//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

func TestFormInvalidSubmitShowsOOBErrors(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "form")

	form := pg.Locator("form[hx-post='/demos/form/submit']")
	must(t, form.Locator("#signup-name").Fill("Ada Lovelace")) // valid
	must(t, form.Locator("#signup-email").Fill("not-an-email")) // invalid
	hxClick(t, pg, form.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Create account"}))

	// Email field re-rendered OOB with an error; typed value preserved.
	must(t, expect.Locator(pg.Locator("#field-email .field__error")).ToContainText("valid email"))
	must(t, expect.Locator(pg.Locator("#signup-email")).ToHaveValue("not-an-email"))
	// The valid name field has no error.
	must(t, expect.Locator(pg.Locator("#field-name .field__error")).ToHaveCount(0))
	must(t, expect.Locator(pg.Locator("#signup-name")).ToHaveValue("Ada Lovelace"))
	// Plan and terms were empty → errors.
	must(t, expect.Locator(pg.Locator("#field-plan .field__error")).ToBeVisible())
	must(t, expect.Locator(pg.Locator("#field-terms .field__error")).ToBeVisible())
}

func TestFormPartialFixClearsOnlyThatError(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "form")
	form := pg.Locator("form[hx-post='/demos/form/submit']")

	hxClick(t, pg, form.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Create account"}))
	must(t, expect.Locator(pg.Locator("#field-email .field__error")).ToBeVisible())

	// Fix email only; resubmit. Email error clears, others remain.
	must(t, pg.Locator("#signup-email").Fill("ada@example.com"))
	hxClick(t, pg, form.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Create account"}))
	must(t, expect.Locator(pg.Locator("#field-email .field__error")).ToHaveCount(0))
	must(t, expect.Locator(pg.Locator("#field-name .field__error")).ToBeVisible())
}

func TestFormValidSubmitToastsAndResets(t *testing.T) {
	pg := desktop(t)
	openComponent(t, pg, "form")
	form := pg.Locator("form[hx-post='/demos/form/submit']")

	must(t, form.Locator("#signup-name").Fill("Grace Hopper"))
	must(t, form.Locator("#signup-email").Fill("grace@example.com"))
	_, err := form.Locator("#signup-plan").SelectOption(playwright.SelectOptionValues{Values: &[]string{"pro"}})
	must(t, err)
	must(t, form.Locator("input[name='terms']").Check())
	hxClick(t, pg, form.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Create account"}))

	must(t, expect.Locator(pg.Locator("#toast-region .toast").First()).ToContainText("Account created"))
	// Fields reset OOB.
	must(t, expect.Locator(pg.Locator("#signup-name")).ToHaveValue(""))
}
