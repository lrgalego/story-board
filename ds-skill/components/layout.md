# Container, Grid, Stack

Thin templ wrappers over the layout utility classes in `base.css`. `Container` centers content with a max-width; `Grid` is a responsive CSS grid; `Stack` is a flexbox row/column. All are children-only slots.

## API

`Container(class string)` — positional single arg. No props struct, no attrs. Just wraps `children...` in `<div class="container ...">`.

`Grid(p GridProps)`:
| Field | Type | Default | Values |
|-------|------|---------|--------|
| Cols | int | none | 1-6 or 12 |
| ColsMd | int | none | 1-6 or 12 (>= md breakpoint) |
| ColsLg | int | none | 1-6 or 12 (>= lg breakpoint) |
| Gap | int | none | 1, 2, 3, 4, 6, 8 |
| Class | string | "" | |
| Attrs | templ.Attributes | nil | |

`Stack(p StackProps)`:
| Field | Type | Default | Values |
|-------|------|---------|--------|
| Row | bool | false (vertical) | true = horizontal |
| Wrap | bool | false | |
| Gap | int | none | 1, 2, 3, 4, 6, 8 |
| Align | string | "" | start \| center \| end \| stretch |
| Justify | string | "" | start \| center \| end \| between |
| Class | string | "" | |
| Attrs | templ.Attributes | nil | |

Each takes arbitrary `children...` as its content.

## Examples

```templ
@components.Grid(components.GridProps{Cols: 1, ColsMd: 3, Gap: 4}) {
	<div class="demo-cell">One</div>
	<div class="demo-cell">Two</div>
	<div class="demo-cell">Three</div>
}
```

```templ
@components.Stack(components.StackProps{Row: true, Gap: 3, Justify: "between", Align: "center"}) {
	<div>Start</div>
	<div>Middle</div>
	<div>End</div>
}
```

## Gotchas

- `Cols`/`Gap` values map to literal CSS classes (`grid--cols-3`, `gap-4`). An unsupported number silently produces a class with no matching rule — stick to the allowed sets (Cols 1-6/12, Gap 1,2,3,4,6,8).
- `Stack` is vertical by default; set `Row: true` for horizontal.
- `Container` has no `Attrs` param — it is `Container(class string)` only.

Source: internal/ui/components/layout.templ · CSS: layout utilities (`.container`, `.grid`, `.stack`, `.gap-*`) live in static/css/base.css, not a per-component file.
