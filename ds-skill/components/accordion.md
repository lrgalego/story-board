# Accordion

Collapsible sections whose open set is entirely server state. Every toggle is an `hx-get` that re-renders the whole component (`outerHTML` swap on `#<ID>`) with the recomputed open set. The component computes each trigger's toggle URL from the current `Open` slice — clicking an open item drops it, clicking a closed one adds it (or replaces, when not `Multiple`).

## API

`AccordionItem`
- `Value string` — stable id, carried in `?open=<Value>`.
- `Title string` — trigger text.
- `Body templ.Component` — panel content, rendered only when the item is open. Supply a named templ component (e.g. `accordionBody1()`); it is a component, not a string.

`AccordionProps`
- `ID string` — container id and `hx-target` (`#<ID>`).
- `Items []AccordionItem`
- `Open []string` — the `Value`s currently expanded.
- `URL string` — endpoint re-rendering this component; the toggle query is appended.
- `Multiple bool` — `true` lets several items stay open; `false` means opening one closes the rest.
- `Class`, `Attrs`.

## Examples

```templ
// Body is a named templ component, rendered only while the item is open.
templ shippingBody() {
	<p>Ships in 2–3 days.</p>
}

@components.Accordion(components.AccordionProps{
	ID:       "demo-accordion",
	Open:     []string{"shipping"},
	Multiple: false,
	URL:      "/demos/accordion",
	Items: []components.AccordionItem{
		{Value: "shipping", Title: "Shipping", Body: shippingBody()},
		{Value: "returns", Title: "Returns", Body: returnsBody()},
	},
})
```

Handler — collect the repeated `open` params, drop blanks, re-render. Blank `?open=` (a fully-collapsed state) yields an empty slice:

```go
func (s *Server) handleAccordionDemo(w http.ResponseWriter, r *http.Request) {
	var open []string
	for _, v := range r.URL.Query()["open"] {
		if v != "" {
			open = append(open, v)
		}
	}
	if isHX(r) {
		renderFragments(w, r, demos.AccordionFragment(open))
		return
	}
	s.renderPage(w, r, "accordion", "Accordion", demos.AccordionDemo(open))
}
```

## Gotchas

- Each toggle recomputes the entire open set client-side-free: with `Multiple`, the URL carries one `?open=` param per open item (`?open=a&open=b`). Read them with `r.URL.Query()["open"]` (the slice form), not `.Get("open")`.
- Collapsing the last item produces `?URL?open=` (empty value) — that is intentional, meaning "nothing open"; filter empty strings in the handler.
- `Body` is only rendered when the item is open, so its cost is paid only on expand — but it must be a `templ.Component`, not a string or raw HTML.
- The whole component swaps (`outerHTML`); the handler fragment must keep the same `ID`.

See `../patterns/htmx-server-state.md` for the fragment-vs-full-page pattern.

Source: internal/ui/components/accordion.templ · CSS: static/css/components/accordion.css
