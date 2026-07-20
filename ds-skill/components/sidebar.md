# Sidebar

Grouped, filterable navigation menu. State is server-side: the filter input `hx-get`s `FilterURL` and the server re-renders the list; item clicks navigate by `hx-get` into `Target`. The scroll container and filter input live OUTSIDE the swap unit `#<ID>-nav`, so re-renders never lose scroll position or input focus.

## API

`SidebarItem` — one link.
- `Label string` — display text; also what `FilterGroups` matches against.
- `Href string` — link target (used for both `href` and `hx-get`).
- `Active bool` — highlights the item (`sidebar__link--active`, `aria-current="page"`).

`SidebarGroup` — a labeled section.
- `Label string`
- `Items []SidebarItem`

`SidebarProps`
- `ID string` — root id; the re-render unit is `<ID>-nav`, the filter input is `<ID>-filter`.
- `Groups []SidebarGroup`
- `Query string` — current filter text (echoed into the input's `value`).
- `FilterURL string` — endpoint that re-renders the list for `?q=`.
- `FilterVals string` — optional `hx-vals` JSON added to the filter request (e.g. to carry the active slug through filtering).
- `Target string` — `hx-target` for item links, e.g. `"#main"`. Empty means htmx default (the link itself).
- `PushURL bool` — item clicks push their `Href` to the URL bar.
- `OOB bool` — handlers set this so `SidebarNav` re-renders out-of-band (updating active state without touching filter/scroll).
- `Class`, `Attrs`.

`FilterGroups(groups []SidebarGroup, q string) []SidebarGroup` — returns groups whose item labels contain `q` (case-insensitive, trimmed); empty groups are dropped. Both `Sidebar` and `SidebarNav` call it internally — call it yourself only in a handler that renders `SidebarNav` directly.

`Sidebar(p)` — full component: filter input + `SidebarNav`.
`SidebarNav(p)` — the swap unit alone (the grouped, filtered list). Render this from filter handlers.

## Examples

```templ
// Groups nest SidebarItem literals; Active highlights an item.
// FilterURL re-renders the list for ?q=. FilterVals carries extra state.
@components.Sidebar(components.SidebarProps{
	ID:        "sb",
	FilterURL: "/sidebar",
	Target:    "#main",
	PushURL:   true,
	Query:     query,
	Groups: []components.SidebarGroup{
		{Label: "Workspace", Items: []components.SidebarItem{
			{Label: "Dashboard", Href: "/components/sidebar", Active: true},
			{Label: "Projects", Href: "/components/sidebar"},
		}},
	},
})
```

Filter handler — re-render only `SidebarNav`, carrying the active slug through so highlighting survives filtering:

```go
func (s *Server) handleSidebarFilter(w http.ResponseWriter, r *http.Request) {
	p := shellSidebar(r.URL.Query().Get("active"), r.URL.Query().Get("q"))
	renderFragments(w, r, components.SidebarNav(p))
}
```

Because item links carry `hx-include="#<ID>-filter"`, navigation requests also send `q` — build `FilterVals` (e.g. `{"active":"<slug>"}`) so the handler knows which item to mark active on re-render.

## Gotchas

- The filter input and scroll container are OUTSIDE `#<ID>-nav`; only the list swaps. This is deliberate — preserves scroll and focus mid-typing. Don't wrap the whole `Sidebar` as the swap target.
- Item links `hx-include` the filter input, so every navigation request carries `?q=<current filter>`. Handlers that render the destination must ignore/preserve it as appropriate.
- The filter input triggers on `input changed delay:150ms, search` — debounced, so rapid typing is one request per pause, not per keystroke.
- `FilterURL` re-renders with `hx-swap="outerHTML"`, so the handler must return a `SidebarNav` whose root id is still `<ID>-nav`, or subsequent filters lose their target.
- `OOB` is for handlers pushing an active-state change from an unrelated request; it is not needed for normal filtering.

See `../patterns/htmx-server-state.md` for the fragment-vs-full-page pattern.

Source: internal/ui/components/sidebar.templ · CSS: static/css/components/sidebar.css
