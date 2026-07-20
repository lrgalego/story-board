# Styling & theming

Vanilla CSS, no build step: edit `static/css/**` and reload. One file per component in `static/css/components/`, imported through the hand-maintained manifest `static/css/app.css` (order: base.css → shell.css → demo.css → components). A new CSS file does nothing until its `@import` line is added to `app.css`.

## Design tokens (`static/css/base.css`)

All colors are oklch CSS custom properties on `:root`, overridden by `.dark`:

- Surfaces/text: `--background`, `--foreground`, `--card(-foreground)`, `--popover(-foreground)`
- Intent: `--primary(-foreground)`, `--secondary(-foreground)`, `--muted(-foreground)`, `--accent(-foreground)`, `--destructive(-foreground)`, `--success(-foreground)`
- Chrome: `--border`, `--input`, `--ring`, `--overlay`
- Shape/elevation: `--radius`, `--radius-sm/md/lg/xl`, `--shadow-sm/md/lg`
- Type: `--font-sans`, `--font-mono`, `--text-xs…--text-3xl`

**Never hardcode colors** — use tokens so dark mode works for free.

## Dark mode

Server-side, cookie-driven, no flash: middleware (`internal/theme`) reads the `theme` cookie into ctx; `layout.Base` renders `<html class="dark">` accordingly. Toggle = `hx-post="/theme/toggle"` → server flips the cookie and answers `HX-Refresh: true`. In CSS, dark styles come only from the `.dark` token overrides — components should not need their own `.dark` rules.

## Class conventions

- BEM-lite: block `btn`, modifier `btn--secondary`, element `card__header`.
- Components merge caller classes with `ui.Cn(...)` (`internal/ui/cn.go`) — simple join of non-empty strings, no conflict resolution. Don't pass classes that fight built-in variants.
- Shared utilities in `base.css` you can use anywhere: `.container`, `.stack`/`.grid` + modifiers, `.gap-1/2/3/4/6/8`, `.visually-hidden`, `.text-muted`, `.icon`, `.htmx-request`.

## Visual fundamentals (match these when styling anything new)

- Every interactive element has hover / focus-visible / active / disabled states; focus ring uses `outline: 2px solid var(--ring)`.
- Micro-motion 120–250ms; `prefers-reduced-motion` is globally honored in base.css.
- Tabular figures (`font-variant-numeric: tabular-nums`) wherever numbers align (tables, counters).
- Overlays share one elevation language (`--shadow-lg`, `--overlay` backdrop).
