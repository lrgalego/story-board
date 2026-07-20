# Textarea

Multi-line text input. Same behavior model as `Input` (see `input.md`); shares the `input` CSS class plus a `textarea` modifier.

## API

```go
type TextareaProps struct {
	ID          string
	Name        string
	Value       string
	Placeholder string
	Rows        int  // defaults to 3 when <= 0
	Disabled    bool
	Invalid     bool // sets aria-invalid="true"
	Class       string
	Attrs       templ.Attributes
}
```

## Examples

```templ
@components.Textarea(components.TextareaProps{Placeholder: "Tell us about your project", Rows: 4})
@components.Textarea(components.TextareaProps{Value: "Too short", Invalid: true})
```

## Gotchas

- `Value` renders as the element's text content (not a `value` attribute).
- `Rows <= 0` falls back to 3.

Source: internal/ui/components/input.templ · CSS: static/css/components/input.css
