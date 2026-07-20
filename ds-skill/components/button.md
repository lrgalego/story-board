# Button

Clickable `<button>` in six variants and four sizes. Stateless; attach behavior (htmx, submit) via `Type` and `Attrs`.

## API

```go
type ButtonProps struct {
	Variant  ButtonVariant // "" (default/primary)
	Size     ButtonSize    // "" (default)
	Type     string        // defaults to "button"; use "submit" inside a form
	Disabled bool
	Class    string
	Attrs    templ.Attributes
}
```

- `Variant`: `ButtonDefault` (filled primary, zero value) | `ButtonSecondary` | `ButtonDestructive` | `ButtonOutline` | `ButtonGhost` | `ButtonLink`
- `Size`: `SizeDefault` (zero value) | `SizeSm` | `SizeLg` | `SizeIcon` (square, single-icon)
- Children are the button label (slot).

## Examples

```templ
@components.Button(components.ButtonProps{}) {
	Default
}
@components.Button(components.ButtonProps{Variant: components.ButtonDestructive}) {
	Delete
}
```

Icon-only button (see `Attrs` for the required label):

```templ
@components.Button(components.ButtonProps{
	Size:    components.SizeIcon,
	Variant: components.ButtonOutline,
	Attrs:   templ.Attributes{"aria-label": "Settings"},
}) {
	@components.IconSettings()
}
```

htmx-driven — `Attrs` carries any `hx-*` attribute (see `../patterns/htmx-server-state.md`):

```templ
@components.Button(components.ButtonProps{
	Variant: components.ButtonOutline,
	Attrs: templ.Attributes{
		"hx-post": "/demos/toast/trigger",
		"hx-swap": "none",
	},
}) {
	Fire a toast
}
```

## Gotchas

- `Type` defaults to `"button"` (not `"submit"`). Inside a `<form>`, the submit button must set `Type: "submit"` explicitly.
- `SizeIcon` renders no text, so it needs `Attrs: templ.Attributes{"aria-label": ...}` for accessibility.
- `Disabled` drops pointer events and dims to 50%.

Source: internal/ui/components/button.templ · CSS: static/css/components/button.css
