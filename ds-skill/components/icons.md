# Icons

Inline-SVG icon set (lucide-derived paths). Every icon is a no-argument templ that renders a 1em-square `<svg class="icon">` with `stroke="currentColor"`, so icons inherit the surrounding text's color and scale with its `font-size`, and adapt to both themes automatically. They are `aria-hidden` by default.

## API

All icons take no arguments, e.g. `IconCheck()`. The 23 exported icons:

`IconSun` · `IconMoon` · `IconX` · `IconCheck` · `IconChevronDown` · `IconChevronLeft` · `IconChevronRight` · `IconChevronsUpDown` · `IconArrowUp` · `IconArrowDown` · `IconSearch` · `IconInfo` · `IconAlertTriangle` · `IconCheckCircle` · `IconBold` · `IconItalic` · `IconUnderline` · `IconStrikethrough` · `IconList` · `IconListOrdered` · `IconEraser` · `IconMenu` · `IconSettings`

## Examples

```templ
@components.Button(components.ButtonProps{}) {
	@components.IconCheck()
	Save
}
@components.Badge(components.BadgeSuccess, nil) {
	@components.IconCheckCircle()
	Deployed
}
```

## Gotchas

- Size/color are inherited, not props — to resize or recolor, set `font-size`/`color` on a parent element; there is no size or class argument.
- The internal `icon(attrs)` base templ is unexported — you cannot add arbitrary icons from outside the package.

Source: internal/ui/components/icons.templ · CSS: `.icon` rules live in static/css/base.css (not a per-component file).
