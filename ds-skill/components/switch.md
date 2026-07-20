# Switch

A checkbox with `role="switch"`, styled as a toggle. Checked state is server state — pass `Checked`.

## API

```go
type SwitchProps struct {
	ID       string
	Name     string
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
	@components.Switch(components.SwitchProps{Name: "notifications", Checked: true})
	Email notifications
}
@components.Label(components.LabelProps{}) {
	@components.Switch(components.SwitchProps{Name: "marketing"})
	Marketing emails
}
```

## Gotchas

- No `Value` field — it submits the browser default (`"on"`) when checked.
- Disabled switches render as a hollow outlined track so they can never be mistaken for enabled-off.

Source: internal/ui/components/switch.templ · CSS: static/css/components/switch.css
