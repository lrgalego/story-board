# Select

Native `<select>`, styled to match the other controls. The selected option is server state — pass `Value`; there is no client state.

## API

```go
type SelectProps struct {
	ID          string
	Name        string
	Value       string // marks the matching option selected
	Placeholder string // renders a disabled first option, selected while Value == ""
	Options     []SelectOption
	Disabled    bool
	Invalid     bool // sets aria-invalid="true"
	Class       string
	Attrs       templ.Attributes
}

type SelectOption struct {
	Value    string
	Label    string
	Disabled bool // per-option disable
}
```

## Examples

```templ
@components.Select(components.SelectProps{
	Name:        "fruit",
	Placeholder: "Pick a fruit",
	Options: []components.SelectOption{
		{Value: "apple", Label: "Apple"},
		{Value: "banana", Label: "Banana"},
		{Value: "durian", Label: "Durian", Disabled: true},
	},
})
```

With a preselected value:

```templ
@components.Select(components.SelectProps{
	Name:  "fruit",
	Value: "cherry",
	Options: []components.SelectOption{
		{Value: "apple", Label: "Apple"},
		{Value: "cherry", Label: "Cherry"},
	},
})
```

## Gotchas

- The placeholder option is `disabled` and only rendered when `Placeholder != ""`; it shows as selected while `Value` is empty.
- A non-empty `Value` that matches no option leaves nothing visibly selected.

Source: internal/ui/components/select.templ · CSS: static/css/components/select.css
