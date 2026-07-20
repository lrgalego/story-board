# Label

Form label. Wrap a control to get a clickable row, or point `For` at a control's id.

## API

```go
type LabelProps struct {
	For   string // id of the control the label points at (omit when wrapping)
	Class string
	Attrs templ.Attributes
}
```

Children are the label content (slot) — text and/or a wrapped control.

## Examples

Wrapping a control (clicking the text toggles it):

```templ
@components.Label(components.LabelProps{}) {
	@components.Checkbox(components.CheckboxProps{Name: "ok"})
	Clicking this text toggles the box
}
```

Pointing at a separate control:

```templ
@components.Label(components.LabelProps{For: "email-input"}) {
	Email
}
@components.Input(components.InputProps{ID: "email-input", Name: "email"})
```

## Gotchas

- Labels of disabled controls dim automatically (CSS), so no disabled prop is needed.
- `For` is only emitted when non-empty; the control must have a matching `ID`.

Source: internal/ui/components/label.templ · CSS: static/css/components/label.css
