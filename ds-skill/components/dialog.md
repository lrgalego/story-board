# Dialog / DialogClose

A server-rendered modal. It renders into the global `#modal-root` slot (mounted once in the base layout). Opening is any `hx-get` that targets `#modal-root`; closing swaps the slot back to empty via `GET /modal/close`. The X button, overlay click, and Esc all close it. See `../patterns/htmx-server-state.md` for the full overlay-slot model.

## API

`DialogProps`:

| Field | Type | Default | Notes |
| --- | --- | --- | --- |
| `Title` | `string` | `""` | Rendered as `<h2>` and used as `aria-label`; omitted when empty. |
| `Description` | `string` | `""` | Sub-heading text; omitted when empty. |
| `Class` | `string` | `""` | Appended to the panel element. |
| `Attrs` | `templ.Attributes` | `nil` | Spread onto the panel element. |

`Dialog(p DialogProps)` takes children — the modal body (typically a form). A close X (`@DialogClose { @IconX() }`) is rendered in the header automatically.

`DialogClose()` — no args, takes children. A `<button>` that closes the modal from anywhere inside it. Use it for Cancel buttons and custom close controls.

## Examples

Trigger side — any element opens the dialog by loading an endpoint into the slot:

```templ
@components.Button(components.ButtonProps{Attrs: templ.Attributes{
	"hx-get":    "/demos/dialog/example",
	"hx-target": "#modal-root",
	"hx-swap":   "innerHTML",
}}) {
	Open dialog
}
```

Handler side — render `Dialog(...)` with a form whose submit posts back and swaps nothing (`hx-swap="none"`); validation and closing happen out-of-band:

```go
func (s *Server) handleDialogExample(w http.ResponseWriter, r *http.Request) {
	renderFragments(w, r, demos.DialogExample())
}

func (s *Server) handleDialogSubmit(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PostFormValue("project"))
	if errMsg := validateProjectName(name); errMsg != "" {
		// Re-render just the field OOB with its error; modal stays open.
		renderFragments(w, r, demos.DialogNameField(name, errMsg, true))
		return
	}
	// Valid: empty the slot OOB to close, and append a success toast OOB.
	renderFragments(w, r,
		demos.CloseModalOOB(), // <div id="modal-root" hx-swap-oob="innerHTML"></div>
		components.Toast(components.ToastProps{
			Variant: components.ToastSuccess, Title: "Project created",
			Description: name + " is ready.", OOB: true,
		}),
	)
}
```

The dialog content itself:

```templ
@components.Dialog(components.DialogProps{
	Title:       "New project",
	Description: "Validation happens server-side, inside the modal, via OOB.",
}) {
	<form hx-post="/demos/dialog/submit" hx-swap="none">
		@components.Stack(components.StackProps{Gap: 4}) {
			@DialogNameField("", "", false)
			<div class="dialog__footer">
				@components.DialogClose() {
					Cancel
				}
				@components.Button(components.ButtonProps{Type: "submit"}) {
					Create
				}
			</div>
		}
	</form>
}
```

## Gotchas

- Dialog is **not** playground-whitelisted (deliberately excluded in `internal/play/registry.go` — fullscreen overlays can't render inline). Docs preview it via a live trigger button, and its content example is marked `ReadOnly`.
- Esc and overlay-click close are built in on the panel element (`hx-trigger="keyup[key=='Escape'] from:body"` and a click handler on the overlay) — do not add your own.
- A successful submit does not close the modal by itself; the handler must return `CloseModalOOB()` to empty `#modal-root`.
- Since the submit form uses `hx-swap="none"`, every response is OOB — field errors re-render `Field(..., OOB: true)`, the close and toast ride the same response.

Source: internal/ui/components/dialog.templ · CSS: static/css/components/dialog.css
