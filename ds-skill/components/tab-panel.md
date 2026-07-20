# TabPanel

Responsive variant of [Tabs](./tabs.md) with an identical server-state model (`hx-get` `URL + "?tab=<Value>"`, whole container swaps via `outerHTML`). The only difference is presentation: a top trigger strip at desktop widths becomes a floating bottom menu below 768px, pinned to the visual viewport and safe-area aware (plays well with the mobile address bar hiding/showing).

## API

`TabPanelProps` — same shape and semantics as `TabsProps`.
- `ID string` — container id and `hx-target` (`#<ID>`).
- `Active string` — currently selected tab `Value`.
- `Tabs []Tab` — reuses the `Tab` struct (`Value`, `Label`).
- `URL string` — endpoint re-rendering this component; `?tab=<Value>` appended.
- `PushURL bool`
- `Class`, `Attrs`.

Children = the active panel's content (`tabpanel__panel`), server-chosen per `Active`, exactly as with `Tabs`.

## Examples

```templ
// API matches Tabs. On mobile the trigger strip is position:fixed with
// bottom: max(0.75rem, env(safe-area-inset-bottom)).
@components.TabPanel(components.TabPanelProps{
	ID:     "demo-tabpanel",
	Active: "overview",
	Tabs: []components.Tab{
		{Value: "overview", Label: "Overview"},
		{Value: "activity", Label: "Activity"},
		{Value: "reports", Label: "Reports"},
		{Value: "settings", Label: "Settings"},
	},
	URL: "/demos/tab-panel",
}) {
	<p>At desktop widths the triggers sit on top like regular tabs.</p>
}
```

Handler — same fragment / full-page split as Tabs:

```go
func (s *Server) handleTabPanelDemo(w http.ResponseWriter, r *http.Request) {
	active := r.URL.Query().Get("tab")
	if active == "" {
		active = "overview"
	}
	if isHX(r) {
		renderFragments(w, r, demos.TabPanelFragment(active))
		return
	}
	s.renderPage(w, r, "tab-panel", "Tab Panel", demos.TabPanelDemo(active))
}
```

## Gotchas

- Below 768px the trigger nav becomes `position:fixed` at the bottom of the visual viewport. Reserve bottom padding in surrounding content so the floating menu doesn't cover the last panel rows.
- Same trigger-URL caveats as Tabs: pass a bare path (`?tab=` is appended), and handle `PushURL` deep links with the full-page fallback.
- Inline children are a first-render seed; the server's render per `Active` replaces them on click.

See `../patterns/htmx-server-state.md` for the fragment-vs-full-page pattern.

Source: internal/ui/components/tabs.templ · CSS: static/css/components/tabpanel.css
