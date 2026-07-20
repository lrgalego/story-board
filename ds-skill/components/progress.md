# Progress

Determinate progress bar. The fill width is computed server-side and clamped to `[0, Max]`.

## API

`Progress(p ProgressProps)`.

`ProgressProps`:
- `Value int` — current value; clamped to `0..Max` on render.
- `Max int` — defaults to `100` when `<= 0`.
- `Class string`
- `Attrs templ.Attributes`

Renders `<div role="progressbar">` with `aria-valuenow/valuemin/valuemax` set.

## Examples

```templ
@components.Progress(components.ProgressProps{Value: 60})
@components.Progress(components.ProgressProps{Value: 3, Max: 4}) // custom scale
```

## Gotchas

- Determinate only — there is no indeterminate/spinner mode.
- Width is baked into an inline `style` at render time; to animate progress you re-render (e.g. swap the element via htmx).

Source: internal/ui/components/misc.templ · CSS: static/css/components/misc.css
