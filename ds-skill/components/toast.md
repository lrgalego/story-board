# Toast

A server-rendered notification. With `OOB: true`, any handler can append a Toast to its response and htmx inserts it at the top of the fixed `#toast-region` slot (mounted once in the base layout) — regardless of what the main swap targets. It self-dismisses after `DurationSec` via an `hx-get /toasts/dismiss` that returns an empty body; a countdown bar mirrors the timer. See `../patterns/htmx-server-state.md`.

## API

`ToastVariant` (string): `ToastDefault` (`""`) | `ToastSuccess` (`"success"`) | `ToastDestructive` (`"destructive"`). The variant selects the leading icon (info / check-circle / alert-triangle).

`ToastProps`:

| Field | Type | Default | Notes |
| --- | --- | --- | --- |
| `Variant` | `ToastVariant` | `ToastDefault` | See enum above. |
| `Title` | `string` | `""` | Bold heading; omitted when empty. |
| `Description` | `string` | `""` | Body text; omitted when empty. |
| `DurationSec` | `int` | `5` | Auto-dismiss delay. Values `<= 0` fall back to 5. |
| `OOB` | `bool` | `false` | When true, wraps the toast so htmx delivers it to `#toast-region` regardless of the response's main target. |
| `Class` | `string` | `""` | Appended to the toast element. |

`Toast(p ToastProps)` — no children. Renders a `role="status"` card with icon, title/description, a manual dismiss X, and a countdown bar.

## Examples

Trigger side — a button posts with `hx-swap="none"`; the response body is only the OOB toast:

```templ
@components.Button(components.ButtonProps{Variant: components.ButtonOutline, Attrs: templ.Attributes{
	"hx-post": "/demos/toast/trigger",
	"hx-vals": "{\"variant\":\"success\"}",
	"hx-swap": "none",
}}) {
	Success toast
}
```

Handler side — render `Toast(...{OOB: true})` and nothing else, or append it to any other response:

```go
func (s *Server) handleToastTrigger(w http.ResponseWriter, r *http.Request) {
	variant := components.ToastVariant(r.PostFormValue("variant"))
	renderFragments(w, r, components.Toast(components.ToastProps{
		Variant:     variant,
		Title:       "Deploy finished",
		Description: "Rendered on the server, delivered out-of-band.",
		OOB:         true,
	}))
}
```

Appended to an unrelated handler response (the main swap targets whatever it wants; the OOB toast still lands in `#toast-region`):

```go
renderFragments(w, r,
	demos.SomeFieldFragment(...),           // the main swap
	components.Toast(components.ToastProps{  // rides along, OOB
		Variant: components.ToastSuccess, Title: "Saved", OOB: true,
	}),
)
```

## Gotchas

- Without `OOB: true` the toast renders inline wherever it's placed (useful only for previewing anatomy). Real delivery from a handler is **always** `OOB: true`.
- `DurationSec` defaults to 5; pass a large value to make a toast linger. The countdown bar and the auto-dismiss `hx-trigger="load delay:<n>s"` both read this value, so they always agree.
- Self-dismiss and the manual X both `hx-get /toasts/dismiss` (returns empty) and `swap:0.25s` for the fade-out.
- Toast **is** playground-whitelisted (registered in `internal/play/registry.go`), unlike Dialog/SidePanel.

Source: internal/ui/components/toast.templ · CSS: static/css/components/toast.css
