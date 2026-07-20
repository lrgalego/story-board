# Tabs

Server-state tab strip. The active tab is a query param; every trigger is an `hx-get` to `URL + "?tab=<Value>"` that swaps the whole container via `outerHTML`. State never lives on the client — the server re-renders `Tabs` with a new `Active` and the matching panel content.

## API

`Tab` — one trigger.
- `Value string` — appended as `?tab=<Value>`; compared against `Active`.
- `Label string` — button text.

`TabsProps`
- `ID string` — container id and `hx-target` (`#<ID>`).
- `Active string` — the `Value` of the currently selected tab.
- `Tabs []Tab`
- `URL string` — endpoint that re-renders this component; `?tab=<Value>` is appended to each trigger.
- `PushURL bool` — pushes `?tab=…` to the URL bar for deep-linking.
- `Class`, `Attrs`.

Children = the active panel's content, rendered inside `tabs__panel`. The **server** decides what the children are for a given `Active` — the caller's inline children are only shown on the first (server) render and are replaced by the endpoint's render on every click.

## Examples

```templ
// The clicked trigger appends ?tab=<Value>; PushURL makes states deep-linkable.
// Children = the active panel's content (the server chooses per Active).
@components.Tabs(components.TabsProps{
	ID:     "demo-tabs",
	Active: "account",
	Tabs: []components.Tab{
		{Value: "account", Label: "Account"},
		{Value: "password", Label: "Password"},
		{Value: "team", Label: "Team"},
	},
	URL:     "/demos/tabs",
	PushURL: false,
}) {
	<p>Update your account details.</p>
}
```

Handler — HX request returns just the fragment; a deep link (no HX header) returns the full page at that state:

```go
func (s *Server) handleTabsDemo(w http.ResponseWriter, r *http.Request) {
	active := r.URL.Query().Get("tab")
	if active == "" {
		active = "account"
	}
	if isHX(r) {
		renderFragments(w, r, demos.TabsFragment(active))
		return
	}
	s.renderPage(w, r, "tabs", "Tabs", demos.TabsDemo(active))
}
```

## Gotchas

- Inline children are a first-render seed only; on any trigger click the server's render replaces them. Put the real per-tab content in the handler, keyed on `active`.
- Each trigger URL is literally `URL + "?tab=" + Value` — if `URL` already has a query string this produces a malformed `?...?tab=`. Pass a bare path.
- With `PushURL`, the URL accumulates `?tab=value`; deep links must be handled (the full-page fallback above) or a refresh 404s / loses state.
- The whole container swaps (`outerHTML`), so the handler's fragment must re-render with the same `ID` or the next click has no target.

See `../patterns/htmx-server-state.md` for the fragment-vs-full-page pattern.

Source: internal/ui/components/tabs.templ · CSS: static/css/components/tabs.css
