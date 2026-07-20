# Field

The form-row wrapper — label, control (children), and help or error text. Its `ID` makes it the unit of out-of-band re-rendering: a handler can re-render just this field with `hx-swap-oob`. See `../patterns/htmx-server-state.md`.

## API

```go
type FieldProps struct {
	ID    string // required for OOB targeting; rendered as the div id
	Label string // omit to render no label (e.g. checkbox rows)
	For   string // id of the control the label points at
	Error string // non-empty renders error text — wins over Help
	Help  string
	OOB   bool // render with hx-swap-oob="outerHTML"
	Class string
	Attrs templ.Attributes
}
```

Children are the control(s). Wrap the initial render with `OOB: false` and handler re-renders with `OOB: true` so markup never drifts.

## Examples

Help text and an error, paired with `Invalid` on the control:

```templ
@components.Field(components.FieldProps{
	ID: "f-name", Label: "Display name", For: "f-name-input",
	Help: "Shown on your public profile.",
}) {
	@components.Input(components.InputProps{ID: "f-name-input", Name: "display_name"})
}
@components.Field(components.FieldProps{
	ID: "f-email", Label: "Email", For: "f-email-input",
	Error: "That address is already in use.",
}) {
	@components.Input(components.InputProps{ID: "f-email-input", Name: "email", Invalid: true})
}
```

OOB validation pattern — define one field templ used for both initial and handler renders:

```templ
templ SignupEmailField(v SignupValues, e SignupErrors, oob bool) {
	@components.Field(components.FieldProps{
		ID: "field-email", Label: "Email", For: "signup-email",
		Error: e.Email, Help: "We never share it.", OOB: oob,
	}) {
		@components.Input(components.InputProps{
			ID: "signup-email", Type: "email", Name: "email",
			Value: v.Email, Invalid: e.Email != "",
		})
	}
}
```

The form posts with `hx-swap="none"`; the handler re-renders every field OOB (invalid ones gain errors, valid ones keep their submitted values):

```go
// handleFormSubmit, on invalid input:
renderFragments(w, r,
	demos.SignupNameField(v, e, true),
	demos.SignupEmailField(v, e, true),
	// ...one fragment per field, all OOB=true
)
```

## Gotchas

- `ID` is required for OOB targeting — a field without a stable id cannot be re-rendered out of band.
- `Error` wins over `Help`: when both are set only the error shows. Set `Invalid: true` on the control yourself; `Field` does not propagate it.
- `For` must match the control's `ID`, which you set on the control separately.

Source: internal/ui/components/field.templ · CSS: static/css/components/field.css
