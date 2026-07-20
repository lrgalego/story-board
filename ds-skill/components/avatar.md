# Avatar

Image avatar with an initials fallback when no image is set.

## API

`Avatar(p AvatarProps)`.

`AvatarProps`:
- `Src string` — image URL. When empty, `Fallback` initials render instead.
- `Alt string` — alt text (also added as visually-hidden text in fallback mode).
- `Fallback string` — initials shown when `Src` is empty.
- `Size string` — `"sm"` | `""` (default) | `"lg"`.
- `Class string`
- `Attrs templ.Attributes`

## Examples

```templ
@components.Avatar(components.AvatarProps{Src: "/static/images/img-1.svg", Alt: "Dunes"})
@components.Avatar(components.AvatarProps{Src: "/static/images/img-5.svg", Alt: "Lagoon", Size: "lg"})
@components.Avatar(components.AvatarProps{Fallback: "AL", Alt: "Ada Lovelace"})
```

## Gotchas

- Fallback is triggered purely by `Src == ""` — it does not detect a broken image URL at runtime; a bad `Src` shows a broken image, not the initials.

Source: internal/ui/components/avatar.templ · CSS: static/css/components/avatar.css
