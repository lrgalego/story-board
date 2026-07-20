# Badge

Small inline status label. Children-only content; variant sets the color.

## API

`Badge(variant BadgeVariant, attrs templ.Attributes)` — positional args, not a props struct. Renders a `<span>`; content comes from children.

`BadgeVariant`: `BadgeDefault` (`""`) | `BadgeSecondary` | `BadgeDestructive` | `BadgeSuccess` | `BadgeOutline`.

## Examples

```templ
@components.Badge(components.BadgeSuccess, nil) {
	active
}
@components.Badge(components.BadgeOutline, templ.Attributes{"title": "not signed in"}) {
	inactive
}
```

Icons compose naturally as children (they inherit the badge's color and size):

```templ
@components.Badge(components.BadgeSuccess, nil) {
	@components.IconCheckCircle()
	Deployed
}
```

## Gotchas

- No `Class` field — pass extra classes through `attrs` (`templ.Attributes{"class": "..."}`) if needed; the base `badge` class is always applied.

Source: internal/ui/components/badge.templ · CSS: static/css/components/badge.css
