# Checkbox

Pure-CSS styled native checkbox with a springy check animation. Checked state is server state — pass `Checked`.

## API

```go
type CheckboxProps struct {
	ID       string
	Name     string
	Value    string // defaults to "on"
	Checked  bool
	Disabled bool
	Class    string
	Attrs    templ.Attributes
}
```

## Examples

Wrap in a `Label` for a clickable row (see `label.md`):

```templ
@components.Label(components.LabelProps{}) {
	@components.Checkbox(components.CheckboxProps{Name: "terms"})
	Accept terms and conditions
}
@components.Label(components.LabelProps{}) {
	@components.Checkbox(components.CheckboxProps{Name: "news", Checked: true})
	Subscribe to the newsletter
}
```

## Gotchas

- Empty `Value` submits as `"on"`.
- No `Invalid` field — for a validated checkbox, put the error on the wrapping `Field` (see `field.md`).

Source: internal/ui/components/checkbox.templ · CSS: static/css/components/checkbox.css
