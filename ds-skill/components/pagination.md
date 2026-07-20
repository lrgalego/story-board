# Pagination

Windowed page links. Page state is server-side: every link is an `hx-get` carrying `?page=n` (plus any preserved params in `Extra`), swapping `Target` via `outerHTML`. With more than 7 total pages the strip windows around the current page and inserts ellipses; Prev/Next render as disabled `<span>`s at the ends.

## API

`PaginationProps`
- `Page int` — current page (1-based).
- `TotalPages int` — total page count; `<= 7` shows every page, `> 7` windows with ellipses.
- `URL string` — endpoint, e.g. `/demos/table`. Each link is `URL + "?page=n" + Extra`.
- `Extra string` — other query params to preserve, already `&`-prefixed, e.g. `"&sort=name&dir=asc"`.
- `Target string` — `hx-target` for the swap, e.g. `#table-demo`.
- `PushURL bool` — push `?page=n` to the URL bar.
- `Class`, `Attrs`.

Stateless and self-contained — no children.

## Examples

```templ
// TotalPages > 7 windows around the current page with ellipses.
// Extra preserves other query params; Target is the htmx swap target.
@components.Stack(components.StackProps{Gap: 4}) {
	@components.Pagination(components.PaginationProps{Page: 1, TotalPages: 5, URL: "/demos/table", Target: "#table-demo"})
	@components.Pagination(components.PaginationProps{Page: 6, TotalPages: 12, URL: "/demos/table", Target: "#table-demo"})
}
```

Handler — pagination is usually one control inside a larger stateful fragment (a sorted, paged table). Clamp `page`, keep the sort params, and hand both to the fragment which renders the `Pagination` with the right `Extra`:

```go
func (s *Server) handleTableDemo(w http.ResponseWriter, r *http.Request) {
	state := tableState(r) // reads ?page, ?sort, ?dir; clamps page to [1, totalPages]
	if isHX(r) {
		renderFragments(w, r, demos.TableDemoFragment(state))
		return
	}
	s.renderPage(w, r, "table", "Table", demos.TableDemo(state))
}
```

The fragment builds `Extra` from the live sort state, e.g. `Extra: "&sort=" + state.Sort + "&dir=" + state.Dir`, so paging preserves the sort and sorting preserves the page.

## Gotchas

- `Extra` is concatenated raw after `?page=n`, so it must start with `&` and be URL-safe. It is your job to keep it in sync with the other controls (sort, filter) — Pagination doesn't know about them.
- Out-of-range `Page` is not clamped by the component; it renders whatever you pass. Clamp in the handler (see `tableState`) or Prev/Next math can point past the ends.
- Ellipses are non-interactive `<span>`s (`pageWindow` uses `-1` as the marker); Prev at page 1 and Next at the last page are disabled spans, not links.
- The swap is `outerHTML` on `Target`, so `Target` must wrap both the data and this control if paging should refresh them together.

See `../patterns/htmx-server-state.md` for the fragment-vs-full-page pattern.

Source: internal/ui/components/pagination.templ · CSS: static/css/components/pagination.css
