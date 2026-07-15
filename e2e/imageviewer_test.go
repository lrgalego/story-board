//go:build e2e

package e2e

import (
	"testing"

	"github.com/playwright-community/playwright-go"
)

func openLightbox(t *testing.T, pg playwright.Page) playwright.Locator {
	t.Helper()
	openComponent(t, pg, "image-viewer")
	hxClick(t, pg, pg.Locator(".image-thumbs__item").First())
	lightbox := pg.Locator("#modal-root .lightbox")
	// The .lightbox wrapper is 0x0 (its fixed children carry the pixels);
	// assert on the visible stage instead.
	must(t, expect.Locator(lightbox.Locator(".lightbox__stage")).ToBeVisible())
	return lightbox
}

// The thumbnails' hx-get targets the shared /demos/viewer endpoint, whose
// dataset (demos.ViewerImages) has 6 images — the lightbox always reflects
// that set, not the docs example's thumbnail list.
const viewerCount = "6"

func TestLightboxOpens(t *testing.T) {
	pg := desktop(t)
	lightbox := openLightbox(t, pg)
	must(t, expect.Locator(lightbox.Locator(".lightbox__counter")).ToHaveText("1 / "+viewerCount))
	must(t, expect.Locator(lightbox.Locator(".lightbox__image")).ToHaveAttribute("src", "/static/images/img-1.svg"))
}

func TestLightboxKeyboardNavigation(t *testing.T) {
	pg := desktop(t)
	openLightbox(t, pg)

	// Prev/next are htmx keyup listeners on body (same attach race as
	// Escape); retry the arrow until the server index advances.
	arrowUntil := func(key, want string) {
		counter := pg.Locator("#modal-root .lightbox__counter")
		for i := 0; i < 12; i++ {
			must(t, pg.Keyboard().Press(key))
			settle(t, pg)
			if txt, _ := counter.TextContent(); txt == want {
				return
			}
			pg.WaitForTimeout(120)
		}
		must(t, expect.Locator(counter).ToHaveText(want))
	}
	arrowUntil("ArrowRight", "2 / "+viewerCount)
	arrowUntil("ArrowLeft", "1 / "+viewerCount)
}

func TestLightboxBoundaries(t *testing.T) {
	pg := desktop(t)
	lightbox := openLightbox(t, pg)
	// At index 0 there is no Previous control; Next exists.
	must(t, expect.Locator(lightbox.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Previous image"})).ToHaveCount(0))
	must(t, expect.Locator(lightbox.GetByRole("button", playwright.LocatorGetByRoleOptions{Name: "Next image"})).ToHaveCount(1))
}

func TestLightboxEscapeCloses(t *testing.T) {
	pg := desktop(t)
	openLightbox(t, pg)
	escapeToClose(t, pg, "#modal-root .lightbox")
}
