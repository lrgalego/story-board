# Separator

A thin divider rule, horizontal by default or vertical. Renders an empty `<div role="separator">` with the matching `aria-orientation`.

## API

`Separator(orientation string, attrs templ.Attributes)` — positional args, no props struct.

- `orientation`: pass `"vertical"` for a vertical rule; any other value (including `""`) renders horizontal. Sets both the `separator--vertical` class modifier and `aria-orientation`.
- `attrs`: forwarded onto the div.

No children.

## Examples

```templ
@components.Separator("", nil)
```

```templ
@components.Stack(components.StackProps{Row: true, Gap: 3, Align: "center"}) {
	<span>Left</span>
	@components.Separator("vertical", nil)
	<span>Right</span>
}
```

## Gotchas

- Vertical separators need a parent with a defined height (e.g. inside a `Row` Stack); a bare vertical separator in a block flow collapses to nothing.

Source: internal/ui/components/misc.templ · CSS: static/css/components/misc.css
