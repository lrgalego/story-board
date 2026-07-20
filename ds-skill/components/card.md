# Card

Content container with header, content and footer slots. `Card` is the outer wrapper; the part components are children-only sub-slots you compose inside it.

## API

`Card(class string, attrs templ.Attributes)` — positional args. Wraps `children...` in `<div class="card ...">`.

All parts take **no arguments** and render only their `children...`:

| Component | Element | Role |
|-----------|---------|------|
| `CardHeader()` | `<div class="card__header">` | groups title + description |
| `CardTitle()` | `<h3 class="card__title">` | heading |
| `CardDescription()` | `<p class="card__description">` | subheading text |
| `CardContent()` | `<div class="card__content">` | body |
| `CardFooter()` | `<div class="card__footer">` | actions row |

Composition is by convention, not enforced: `CardHeader` > `CardTitle` + `CardDescription`, then `CardContent`, then `CardFooter`.

## Examples

```templ
@components.Card("", nil) {
	@components.CardHeader() {
		@components.CardTitle() {
			Create project
		}
		@components.CardDescription() {
			Deploy your new project in one click.
		}
	}
	@components.CardContent() {
		@components.Field(components.FieldProps{ID: "c-name", Label: "Name", For: "c-name-input"}) {
			@components.Input(components.InputProps{ID: "c-name-input", Name: "name", Placeholder: "my-project"})
		}
	}
	@components.CardFooter() {
		@components.Button(components.ButtonProps{Variant: components.ButtonOutline}) {
			Cancel
		}
		@components.Button(components.ButtonProps{}) {
			Deploy
		}
	}
}
```

## Gotchas

- `Card` takes positional args `(class, attrs)`; every part component (`CardHeader`, `CardTitle`, `CardDescription`, `CardContent`, `CardFooter`) is no-arg and children-only. Pass extra classes/attrs only on the `Card` wrapper.
- `CardTitle` renders an `<h3>` — don't nest another heading inside.

Source: internal/ui/components/card.templ · CSS: static/css/components/card.css
