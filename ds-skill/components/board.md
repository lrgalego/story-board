# Board, BoardColumn, BoardTicket

Kanban-style responsive layout from one server-rendered markup: desktop shows fixed-width horizontally-scrolling lanes with internal vertical scroll; below 768px the board stacks into a single column where each lane becomes a collapsible card group. Collapse is pure-CSS local state — a hidden checkbox per column toggled by its header label (instant, zero JS, no round trip). Ticket movement is app logic: put `hx-*` attributes on `BoardTicket`.

## API

`Board(class string, attrs templ.Attributes)` — positional args. Wraps `children...` (the columns) in `<div class="board ...">`.

`BoardColumn(p BoardColumnProps)`:
| Field | Type | Default | Notes |
|-------|------|---------|-------|
| ID | string | "" | **required** — pairs the collapse checkbox (`{ID}-toggle`) and label |
| Title | string | "" | column heading |
| Count | int | 0 | header count badge; hidden when 0 |
| Status | string | "" | optional status badge text in the header |
| StatusVariant | BadgeVariant | zero | variant for the status badge (see `badge.md`) |
| Open | bool | false | mobile initial state; zero value = COLLAPSED |
| Class | string | "" | |
| Attrs | templ.Attributes | nil | |

Children of `BoardColumn` are the tickets (its column body).

`BoardTicket(attrs templ.Attributes)` — positional arg, no props struct. Renders `children...` inside an `<article class="board__ticket">`. Any `hx-*` (and `role`, etc.) passed via `attrs` lands on the article.

## Examples

```templ
@components.Board("", nil) {
	@components.BoardColumn(components.BoardColumnProps{
		ID: "col-todo", Title: "To do", Count: 3, Open: true,
	}) {
		@components.BoardTicket(nil) {
			<strong>Design login screen</strong>
			<p class="text-muted">Blocked on brand palette.</p>
		}
	}
	@components.BoardColumn(components.BoardColumnProps{
		ID: "col-doing", Title: "In progress", Count: 2,
		Status: "on track", StatusVariant: components.BadgeSuccess,
	}) {
		@components.BoardTicket(nil) {
			<strong>Migrate billing webhooks</strong>
		}
	}
}
```

Tickets with actions — a ticket is just an `<article>`, so any `hx-*` works:

```templ
@components.BoardTicket(templ.Attributes{
	"hx-get":    "/demos/dialog/example",
	"hx-target": "#modal-root",
	"hx-swap":   "innerHTML",
	"role":      "button",
}) {
	<strong>Click me — opens a dialog</strong>
}
```

## Gotchas

- `BoardColumn.ID` is required: it builds the toggle's `id`/`for` (`{ID}-toggle`). Two columns sharing an ID would cross-wire their collapse state.
- `Open` zero value = collapsed on mobile. Set `Open: true` to keep a lane expanded on first paint. On desktop lanes are always open regardless.
- `Count` badge is hidden when 0; `Status` badge is omitted when empty.
- Collapse is local UI state only. Moving tickets / opening detail views is app logic — attach `hx-*` to `BoardTicket`, and re-render affected columns (e.g. OOB swaps) server-side.

Source: internal/ui/components/board.templ · CSS: static/css/components/board.css
