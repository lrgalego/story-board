# Breadcrumb

Path navigation. Each crumb with an `Href` is a link; a crumb with an empty `Href` renders as the current page (`aria-current="page"`). Separators (`IconChevronRight`) are inserted automatically between items.

## API

`Breadcrumb(crumbs []Crumb, attrs templ.Attributes)` — positional args. Renders `<nav aria-label="Breadcrumb"><ol>`.

`Crumb`:
- `Label string`
- `Href string` — empty = current page.

## Examples

```templ
@components.Breadcrumb([]components.Crumb{
	{Label: "Home", Href: "/"},
	{Label: "Components", Href: "/components/breadcrumb"},
	{Label: "Breadcrumb"}, // no Href → current page
}, nil)
```

## Gotchas

- The trailing/current crumb is any crumb with empty `Href`, not just the last one — but conventionally you leave only the last one hrefless.
- Separators are auto-inserted between items; do not add your own.

Source: internal/ui/components/misc.templ · CSS: static/css/components/misc.css
