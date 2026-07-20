# SidePanel

A server-rendered sheet/drawer that slides in from either edge. It renders into the global `#panel-root` slot (mounted once in the base layout). Opening is any `hx-get` targeting `#panel-root`; `GET /panel/close` empties the slot — the swap delay lets the slide-out transition play. Same open/close model as Dialog; see `../patterns/htmx-server-state.md`.

## API

`SidePanelProps`:

| Field | Type | Default | Notes |
| --- | --- | --- | --- |
| `Title` | `string` | `""` | Rendered as `<h2>` and used as `aria-label`; omitted when empty. |
| `Description` | `string` | `""` | Sub-heading text; omitted when empty. |
| `Side` | `string` | `"right"` | `"right"` \| `"left"` — which edge the panel slides from. |
| `Class` | `string` | `""` | Appended to the panel (`<aside>`) element. |
| `Attrs` | `templ.Attributes` | `nil` | Spread onto the panel element. |

`SidePanel(p SidePanelProps)` takes children — the panel body (rendered inside `.side-panel__content`). A close X is rendered in the header automatically; there is no separate exported close control (unlike Dialog).

## Examples

Trigger side — buttons load the panel from either edge (here `side` rides as a query param the handler forwards into props):

```templ
@components.Stack(components.StackProps{Row: true, Gap: 3}) {
	@components.Button(components.ButtonProps{Variant: components.ButtonOutline, Attrs: templ.Attributes{
		"hx-get": "/demos/panel/example?side=right", "hx-target": "#panel-root", "hx-swap": "innerHTML",
	}}) {
		Open right
	}
	@components.Button(components.ButtonProps{Variant: components.ButtonOutline, Attrs: templ.Attributes{
		"hx-get": "/demos/panel/example?side=left", "hx-target": "#panel-root", "hx-swap": "innerHTML",
	}}) {
		Open left
	}
}
```

Handler side — render `SidePanel(...)` into the response:

```go
func (s *Server) handlePanelExample(w http.ResponseWriter, r *http.Request) {
	side := r.URL.Query().Get("side")
	if side != "left" {
		side = "right"
	}
	renderFragments(w, r, demos.PanelExample(side))
}
```

```templ
@components.SidePanel(components.SidePanelProps{
	Title: "Notification settings", Description: "Server-rendered panel content.", Side: side,
}) {
	@components.Stack(components.StackProps{Gap: 4}) {
		@components.Label(components.LabelProps{}) {
			@components.Switch(components.SwitchProps{Name: "mentions", Checked: true})
			Mentions
		}
		<p class="text-muted">Forms in a panel validate OOB exactly like the dialog demo.</p>
	}
}
```

## Gotchas

- SidePanel is **not** playground-whitelisted (deliberately excluded in `internal/play/registry.go` alongside Dialog — fullscreen overlays can't render inline). Docs preview it via a live trigger.
- `Side` only accepts `"left"`; any other value (including `""`) renders on the right. Validate/normalize in the handler as the demo does.
- Esc and overlay-click close are built in — do not add your own.
- Close is `GET /panel/close` (its own endpoint, distinct from `/modal/close`); the `swap:0.25s` delay is what lets the slide-out animation play before the slot empties.
- To close from within an OOB response (e.g. a valid form submit inside the panel), empty `#panel-root` the same way `CloseModalOOB()` empties `#modal-root`.

Source: internal/ui/components/sidepanel.templ · CSS: static/css/components/sidepanel.css
