# Alert

Callout box for statuses and important notes. The leading icon is chosen automatically from the variant. Body text comes from children.

## API

`Alert(p AlertProps)`.

`AlertProps`:
- `Variant AlertVariant` — `AlertDefault` (`""`) | `AlertDestructive` | `AlertSuccess`. Default renders `IconInfo`, destructive `IconAlertTriangle`, success `IconCheckCircle`.
- `Title string` — optional; omitted when empty.
- `Class string`
- `Attrs templ.Attributes`

Renders `<div role="alert">`.

## Examples

```templ
@components.Alert(components.AlertProps{Title: "Heads up!"}) {
	You can change the workspace region in settings.
}
@components.Alert(components.AlertProps{Variant: components.AlertDestructive, Title: "Payment failed"}) {
	Your card was declined. Update the billing details.
}
```

## Gotchas

- The icon is not configurable — it is fixed per variant.

Source: internal/ui/components/alert.templ · CSS: static/css/components/alert.css
