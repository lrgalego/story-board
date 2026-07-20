# DropdownTrigger / DropdownContent / DropdownItem / DropdownLabel / DropdownSeparator

A menu built on the native HTML Popover API: light-dismiss (outside click, Esc) with **zero JavaScript**. On desktop it anchors next to its trigger via CSS anchor positioning; below 768px it presents as a bottom sheet. Unlike Dialog/SidePanel it is a self-contained popover — no server slot involved.

## API

`DropdownTrigger(forID string, class string, attrs templ.Attributes)` — takes children. Renders a `<button popovertarget={forID}>` that toggles the popover; also sets `anchor-name: --<forID>` inline. `class` is applied verbatim (pass button classes directly, e.g. `"btn btn--outline"`).

`DropdownContent(p DropdownProps)` — takes children (the menu items). `DropdownProps`:

| Field | Type | Default | Notes |
| --- | --- | --- | --- |
| `ID` | `string` | — | **Must equal** the trigger's `forID`. Feeds `id`, `position-anchor: --<ID>`. |
| `Align` | `string` | `"start"` | `"start"` \| `"end"` — horizontal alignment against the anchor. |
| `Class` | `string` | `""` | Appended to the popover element. |
| `Attrs` | `templ.Attributes` | `nil` | Spread onto the popover element. |

`DropdownItem(attrs templ.Attributes)` — takes children. A `<button class="dropdown__item">`; pass htmx attrs to make it act (e.g. `hx-post`).

`DropdownLabel()` — no args, takes children. A non-interactive section heading.

`DropdownSeparator()` — no args, no children. A `role="separator"` divider.

## Examples

Trigger and content pair through the shared id; items are buttons carrying htmx attrs:

```templ
@components.DropdownTrigger("docs-menu", "btn btn--outline", nil) {
	Open menu
	@components.IconChevronDown()
}
@components.DropdownContent(components.DropdownProps{ID: "docs-menu"}) {
	@components.DropdownLabel() {
		My account
	}
	@components.DropdownItem(nil) {
		Profile
	}
	@components.DropdownSeparator()
	@components.DropdownItem(templ.Attributes{
		"hx-post": "/demos/toast/trigger",
		"hx-vals": "{\"title\":\"Logged out\"}",
		"hx-swap": "none",
	}) {
		Log out (fires a toast)
	}
}
```

An item that posts (`hx-swap="none"`) reaches a normal handler, which can return an OOB toast — nothing dropdown-specific is needed server-side.

## Gotchas

- `DropdownContent.ID` and `DropdownTrigger`'s `forID` **must match** — they wire `popovertarget` to the popover `id` and drive `anchor-name` / `position-anchor`. A mismatch means the button opens nothing.
- The id is interpolated straight into a CSS custom property (`--<id>`), so keep it **identifier-safe** (letters, digits, dashes — no spaces or leading digit). It must also be unique per page.
- Positioning degrades gracefully: browsers without CSS anchor positioning center the menu; it stays fully functional.
- Light-dismiss (outside click, Esc) and the mobile bottom-sheet are handled by the platform + CSS — there is no JS and no state to manage.

Source: internal/ui/components/dropdown.templ · CSS: static/css/components/dropdown.css
