---
name: ui-components
description: Use when building or modifying UI in this repo — pages, views, demos, or anything composed from story-board components (Button, Card, Board, Dialog, Tabs, …). Covers component APIs, usage examples, htmx/server-state patterns, styling, and how to add new components.
---

# story-board component library

Server-rendered Go + templ + htmx component library (shadcn-inspired). No JS build, no npm. Interactivity = server round-trips via htmx; the server renders fragments and OOB swaps.

## Core conventions (apply to every component)

- **Package**: `story-board/internal/ui/components`, imported as `components`. In `.templ` files: `@components.Name(props) { children }`. After editing `.templ` files run `templ generate` (or have `make dev` watching).
- **Props**: most components take a single `XxxProps` struct with `Class string` (extra CSS classes) and `Attrs templ.Attributes` — `Attrs` is the hook for `hx-*`, `aria-*`, `data-*`, `id`, etc.
- **Positional exceptions** (no props struct): `Container(class)`, `Card(class, attrs)`, `Board(class, attrs)`, `BoardTicket(attrs)`, `Separator(orientation, attrs)`, `Skeleton(class)`, `Badge(variant, attrs)`, `Breadcrumb(crumbs, attrs)`, `Table(attrs)`/`TableRow(attrs)`/`TableHead(attrs)`/`TableCell(attrs)`, `DropdownTrigger(forID, class, attrs)`, `DropdownItem(attrs)`. Structural parts (CardHeader, TableBody, DropdownLabel, all icons, …) are no-arg, children-only.
- **No JS registration**: htmx is loaded once in `internal/ui/layout/base.templ`. Attach behavior with `hx-*` attributes through `Attrs`.
- **Class merging**: `ui.Cn(...)` (`internal/ui/cn.go`) joins non-empty class strings — no conflict resolution; don't pass classes that fight the component's own variants.
- **Page shell**: `layout.Base(title, body)` renders the full document (theme class, CSS, htmx, and the `#toast-region` / `#modal-root` / `#panel-root` overlay slots). `layout.Shell(sidebar, content)` is the storybook chrome.

## Pattern references (read when relevant)

- [patterns/htmx-server-state.md](patterns/htmx-server-state.md) — OOB swaps, form validation via OOB `Field`s, overlay slots, fragment-vs-full-page rendering, close endpoints. Read before wiring any interactive/stateful UI.
- [patterns/styling.md](patterns/styling.md) — design tokens (oklch CSS vars), dark mode, BEM-lite class conventions, per-component CSS files. Read before writing/overriding CSS.
- [patterns/authoring.md](patterns/authoring.md) — checklist for adding a new component (templ + CSS + registries + docs + tests), playground snippet grammar and whitelist. Read before creating a component or docs example.

## Component index

Load `components/<file>` only for the components you're actually using.

### Form

| Component | What it is | Reference |
|---|---|---|
| Button | Clickable button, 6 variants × 4 sizes | [components/button.md](components/button.md) |
| Input | Single-line text input (+ invalid state) | [components/input.md](components/input.md) |
| Textarea | Multi-line input | [components/textarea.md](components/textarea.md) |
| Select | Native select with options + placeholder | [components/select.md](components/select.md) |
| Checkbox | Styled checkbox | [components/checkbox.md](components/checkbox.md) |
| Radio Group | Radio list with labels/descriptions | [components/radio-group.md](components/radio-group.md) |
| Switch | Toggle (role=switch) | [components/switch.md](components/switch.md) |
| Label | Form label | [components/label.md](components/label.md) |
| Field | Form row wrapper: label + control + error/help; the OOB re-render unit | [components/field.md](components/field.md) |
| Editor | Rich-text contenteditable, server-synced + sanitized | [components/content-editable.md](components/content-editable.md) |

### Layout

| Component | What it is | Reference |
|---|---|---|
| Container / Grid / Stack | Max-width wrapper, responsive grid, flex stack | [components/layout.md](components/layout.md) |
| Board | Responsive kanban (lanes → collapsible groups on mobile) | [components/board.md](components/board.md) |
| Card | Card with Header/Title/Description/Content/Footer parts | [components/card.md](components/card.md) |
| Separator | Horizontal/vertical rule | [components/separator.md](components/separator.md) |

### Display

| Component | What it is | Reference |
|---|---|---|
| Badge | Status pill, 5 variants | [components/badge.md](components/badge.md) |
| Alert | Callout with icon, title, description | [components/alert.md](components/alert.md) |
| Table | Table primitives + sortable server-state headers | [components/table.md](components/table.md) |
| Avatar | Image with initials fallback, 3 sizes | [components/avatar.md](components/avatar.md) |
| Skeleton | Loading placeholder | [components/skeleton.md](components/skeleton.md) |
| Progress | Progress bar (role=progressbar) | [components/progress.md](components/progress.md) |
| Breadcrumb | Breadcrumb trail | [components/breadcrumb.md](components/breadcrumb.md) |
| Icons | 23 inline-SVG icons, stroke = currentColor | [components/icons.md](components/icons.md) |
| Image Viewer | Thumbnail grid + server-driven lightbox | [components/image-viewer.md](components/image-viewer.md) |

### Overlay

| Component | What it is | Reference |
|---|---|---|
| Dialog | Modal rendered into `#modal-root` via htmx | [components/dialog.md](components/dialog.md) |
| Side Panel | Sheet/drawer into `#panel-root` | [components/side-panel.md](components/side-panel.md) |
| Dropdown | Popover-API menu, zero JS, anchor-positioned | [components/dropdown.md](components/dropdown.md) |
| Toast | Server-rendered notification, OOB into `#toast-region` | [components/toast.md](components/toast.md) |

### Navigation

| Component | What it is | Reference |
|---|---|---|
| Sidebar | Filterable grouped nav, scroll/focus-preserving swaps | [components/sidebar.md](components/sidebar.md) |
| Tabs | Server-state tab strip | [components/tabs.md](components/tabs.md) |
| Tab Panel | Responsive tabs: top strip / bottom menu on mobile | [components/tab-panel.md](components/tab-panel.md) |
| Accordion | Server-state open/close set | [components/accordion.md](components/accordion.md) |
| Pagination | Windowed page links, server-side state | [components/pagination.md](components/pagination.md) |

Catalog entries `form` (OOB validation demo) and `playground` (docs infrastructure) are covered in [patterns/htmx-server-state.md](patterns/htmx-server-state.md) and [patterns/authoring.md](patterns/authoring.md) respectively.
