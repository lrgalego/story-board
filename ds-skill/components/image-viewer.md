# Image Viewer

Thumbnail grid (`ImageThumbs`) that opens a full-screen lightbox (`ImageLightbox`) into `#modal-root`. Clicking a thumbnail hx-gets the lightbox at that index; prev/next (buttons or arrow keys) and Esc are all hx-gets — the current index is pure server state, never client-side. `ViewerImage` is the shared image model.

## API

`ViewerImage`:
- `Src string` — full-size image.
- `Thumb string` — thumbnail; falls back to `Src` when empty.
- `Caption string` — used as alt text and shown in the lightbox figcaption.

`ImageThumbs(p ImageThumbsProps)` — the gallery grid.

`ImageThumbsProps`:
- `Images []ViewerImage`
- `URL string` — lightbox endpoint; `?img=<index>` is appended per thumbnail (targets `#modal-root`, `hx-swap="innerHTML"`).
- `Class string`
- `Attrs templ.Attributes`

`ImageLightbox(p ImageLightboxProps)` — the full-screen viewer, normally returned by the handler (not placed directly in a page).

`ImageLightboxProps`:
- `Images []ViewerImage`
- `Index int` — which image to show.
- `URL string` — same endpoint; prev/next hx-get `?img=Index±1`.

Prev/next buttons are omitted at the ends. Close is wired to the overlay click, the close button, and `keyup Escape` — all hx-get `/modal/close` into `#modal-root`.

## Examples

Gallery:

```templ
@components.ImageThumbs(components.ImageThumbsProps{
	URL: "/demos/viewer",
	Images: []components.ViewerImage{
		{Src: "/static/images/img-1.svg", Caption: "Dunes at dusk"},
		{Src: "/static/images/img-2.svg", Caption: "Forest canopy"},
	},
})
```

Lightbox handler — clamp the index and render the lightbox at that state:

```go
func (s *Server) handleImageViewer(w http.ResponseWriter, r *http.Request) {
	idx, _ := strconv.Atoi(r.URL.Query().Get("img"))
	if idx < 0 {
		idx = 0
	}
	if idx >= len(demos.ViewerImages) {
		idx = len(demos.ViewerImages) - 1
	}
	renderFragments(w, r, components.ImageLightbox(components.ImageLightboxProps{
		Images: demos.ViewerImages,
		Index:  idx,
		URL:    "/demos/viewer",
	}))
}
```

The page must contain a `#modal-root` element and serve `/modal/close` (returning empty) for the close wiring. See `../patterns/htmx-server-state.md`.

## Gotchas

- `ImageLightbox` is NOT playground-whitelisted (fullscreen overlays are deliberately excluded from the live-doc evaluator); `ImageThumbs` is. Preview the lightbox via its handler/demo, not a playground snippet.
- `ImageLightbox` indexes `p.Images[p.Index]` directly — the handler must clamp `Index` into range or it panics on an out-of-bounds `?img=`.
- Arrow-key nav is bound `from:body`, so it works anywhere while the lightbox is open — but only because the prev/next buttons carry those triggers; at the ends those buttons (and their key bindings) are absent.

Source: internal/ui/components/imageviewer.templ · CSS: static/css/components/imageviewer.css
