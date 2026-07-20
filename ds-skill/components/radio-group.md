# RadioGroup

Group of native radios rendered as labeled rows with optional descriptions. The checked item comes from the server via `Value`.

## API

```go
type RadioGroupProps struct {
	Name  string
	Value string // the checked item (matches a RadioItem.Value)
	Items []RadioItem
	Class string
	Attrs templ.Attributes
}

type RadioItem struct {
	Value       string
	Label       string
	Description string // optional secondary line
	Disabled    bool
}
```

Renders a `<div role="radiogroup">`; each item is a `<label>` wrapping the radio.

## Examples

```templ
@components.RadioGroup(components.RadioGroupProps{
	Name:  "plan",
	Value: "pro",
	Items: []components.RadioItem{
		{Value: "free", Label: "Free", Description: "For side projects and evaluation."},
		{Value: "pro", Label: "Pro", Description: "For small teams that ship."},
		{Value: "enterprise", Label: "Enterprise", Description: "Custom contracts and SSO.", Disabled: true},
	},
})
```

## Gotchas

- No `ID` field on the group; radios share `Name` and are matched by `Value`. Disabled applies per `RadioItem`, not group-wide.

Source: internal/ui/components/checkbox.templ · CSS: static/css/components/checkbox.css
