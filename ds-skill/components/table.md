# Table

Composable table primitives that mirror HTML table structure, plus `SortableHead` for server-state sorting. `SortableHead` renders a column header as an hx-get link; the handler owns all state (sort column, direction, page) — it recomputes them from query params and re-renders the whole table fragment. Pagination is delegated to `Pagination` (see `pagination.md`).

## API

All slot parts take positional args (or none) rather than props structs:

- `Table(attrs templ.Attributes)` — wraps its children in `<div class="table-wrap"><table>`.
- `TableCaption()` — children only; renders `<caption>` (displays below the table).
- `TableHeader()` — children only; `<thead>`.
- `TableBody()` — children only; `<tbody>`.
- `TableRow(attrs templ.Attributes)` — `<tr>`.
- `TableHead(attrs templ.Attributes)` — `<th>`.
- `TableCell(attrs templ.Attributes)` — `<td>`.

`SortableHead(p SortableHeadProps)` — a `<th>` containing a sort link.

`SortableHeadProps`:
- `Label string` — header text.
- `Column string` — this column's sort key.
- `Sort string` — currently-sorted column (from handler state).
- `Dir string` — `"asc"` | `"desc"` (current direction).
- `URL string` — endpoint that renders the table, e.g. `/demos/table`.
- `Target string` — htmx target, e.g. `#table-demo`.
- `Extra string` — extra query params to preserve, e.g. `"&page=1"`.

The link toggles direction when `Sort == Column`, otherwise defaults to `asc`; the indicator shows `IconChevronsUpDown` (unsorted), `IconArrowUp` (asc), or `IconArrowDown` (desc). It sets `hx-swap="outerHTML"` and `hx-push-url="true"`.

## Examples

Static composition:

```templ
@components.Table(nil) {
	@components.TableHeader() {
		@components.TableRow(nil) {
			@components.TableHead(nil) { Name }
			@components.TableHead(nil) { Status }
		}
	}
	@components.TableBody() {
		@components.TableRow(nil) {
			@components.TableCell(nil) { Ada Lovelace }
			@components.TableCell(nil) {
				@components.Badge(components.BadgeSuccess, nil) { active }
			}
		}
	}
	@components.TableCaption() { Two of the greats. }
}
```

Sortable, server-state table. The fragment (id matches `Target`) is the re-render unit — sort links and page links all swap it whole:

```templ
templ TableDemoFragment(s TableState) {
	<div id="table-demo">
		@components.Table(nil) {
			@components.TableHeader() {
				@components.TableRow(nil) {
					@components.SortableHead(components.SortableHeadProps{
						Label: "Name", Column: "name",
						Sort: s.Sort, Dir: s.Dir,
						URL: "/demos/table", Target: "#table-demo"})
					// … more SortableHead columns …
				}
			}
			@components.TableBody() {
				for _, p := range s.Rows { /* cells for current page */ }
			}
		}
		@components.Pagination(components.PaginationProps{
			Page: s.Page, TotalPages: s.TotalPages,
			URL: "/demos/table", Extra: "&sort=" + s.Sort + "&dir=" + s.Dir,
			Target: "#table-demo", PushURL: true})
	</div>
}
```

Handler shape — read `sort`/`dir`/`page` from the query, compute state, and (for htmx requests) return only the fragment:

```go
func (s *Server) handleTableDemo(w http.ResponseWriter, r *http.Request) {
	state := tableState(r) // reads r.URL.Query() sort/dir/page, sorts+pages rows
	if isHX(r) {
		renderFragments(w, r, demos.TableDemoFragment(state))
		return
	}
	s.renderPage(w, r, "table", "Table", demos.TableDemo(state)) // deep-link full page
}
```

The handler must whitelist sort columns and clamp `page` into range itself — `SortableHead` only builds links, it does not validate. See `../patterns/htmx-server-state.md`.

## Gotchas

- `Table` auto-wraps in a `.table-wrap` scroll container that adds horizontal scrolling on overflow — you do not add it.
- `TableCaption` renders visually below the table regardless of where you place it in the children.
- `SortableHead` state lives entirely on the server; there is no client-side sort. A missing/invalid `sort` param means the handler picks the default, not the component.

Source: internal/ui/components/table.templ · CSS: static/css/components/table.css
