# Input

Single-line text `<input>`. Value is server state — pass `Value`.

## API

```go
type InputProps struct {
	ID          string
	Type        string // defaults to "text"; any HTML input type
	Name        string
	Value       string
	Placeholder string
	Disabled    bool
	Invalid     bool // sets aria-invalid="true", driving destructive styling
	Class       string
	Attrs       templ.Attributes
}
```

## Examples

```templ
@components.Input(components.InputProps{Placeholder: "Email address", Type: "email"})
@components.Input(components.InputProps{Value: "prefilled", Name: "handle"})
```

Invalid and disabled states:

```templ
@components.Input(components.InputProps{Value: "not-an-email", Invalid: true})
@components.Input(components.InputProps{Placeholder: "Disabled", Disabled: true})
```

## Gotchas

- `Invalid` only styles the control; the error message lives on the wrapping `Field` (see `field.md`).
- `ID` is only emitted when non-empty; set it when a `Label`/`Field` needs to point at the control via `For`.

Source: internal/ui/components/input.templ · CSS: static/css/components/input.css
