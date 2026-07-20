# Skeleton

Loading placeholder with a shimmer sweep. Shape and size come entirely from the class you pass.

## API

`Skeleton(class string)` — single positional arg, not a props struct. Renders `<div class="skeleton <class>">`.

## Examples

```templ
@components.Stack(components.StackProps{Row: true, Gap: 4, Align: "center"}) {
	@components.Skeleton("skeleton--avatar")
	@components.Stack(components.StackProps{Gap: 2}) {
		@components.Skeleton("skeleton--line-lg")
		@components.Skeleton("skeleton--line-sm")
	}
}
```

## Gotchas

- Has no intrinsic size — without a shape class (or width/height utility) it collapses. `skeleton--avatar`, `skeleton--line-lg`, `skeleton--line-sm` are provided in the CSS; any width/height/radius class also works.

Source: internal/ui/components/misc.templ · CSS: static/css/components/misc.css
