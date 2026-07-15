# story-board

A server-rendered component library built with **Go (std `net/http`)**, **[templ](https://templ.guide)**, **htmx** and **vanilla CSS** — inspired by shadcn/ui.

Run it and you get a storybook-style index with **live, editable documentation**: every example is a Preview/Code tab pair — the Code tab holds a commented templ snippet you can edit and Run, and the server parses, whitelist-evaluates and re-renders it. Every interaction is server-driven; htmx re-renders only the fragments that change, often via out-of-band (OOB) swaps.

## Quick start

```sh
brew install go templ   # once
make dev                # templ watch + server, hot reload on http://localhost:7331
# or
make run                # plain build + run on http://localhost:8080
```

CSS has no build step: edit `static/css/**` and reload.

## Architecture

| Piece | Where | How it works |
|---|---|---|
| Components | `internal/ui/components/*.templ` | Props struct + `Attrs templ.Attributes` spread, `{ children... }` slots, typed variants |
| Styles | `static/css/components/*.css` | One file per component, BEM-lite class names, design tokens from `base.css`; `app.css` is the `@import` manifest |
| Dark mode | `internal/theme` + cookie | Middleware reads the `theme` cookie into ctx; `<html class="dark">` is rendered server-side (no flash). Toggle = `hx-post /theme/toggle` → `HX-Refresh: true` |
| Rendering | `internal/server/render.go` | `HX-Request` header → bare fragment (+ OOB sidebar re-render); direct navigation → full document. `Vary: HX-Request` always |
| Catalog | `internal/registry` | Ordered slug/name/group list driving the sidebar, routing and demo dispatch |
| Docs | `internal/docs` | Pure-data example registry: `{ID, Title, Note, Src, ReadOnly}` per example, one file per component |
| Playground | `internal/play` + `components/playground.templ` | Snippet evaluator (block scanner + `go/parser` args + reflection over a whitelisted component registry) behind `POST /play/{slug}/{example}`; snippet source rides round trips as form state |
| Demos | `internal/ui/demos` + `internal/server/demos.go` | Handlers own all state (query params, in-memory stores) and answer with fragments/OOB; fragments double as the docs' read-only previews |

### Server-state + OOB patterns proven by the demos

- **Form**: posts with `hx-swap="none"`; server responds only with OOB `Field` fragments (errors in, values preserved) + a toast on success.
- **Toast**: response body is just the toast wrapped in an `hx-swap-oob="afterbegin:#toast-region"` wrapper; self-dismisses via `hx-trigger="load delay:5s"`.
- **Table**: sort/pagination as query params, `hx-push-url` deep links.
- **Tabs / Tab Panel / Accordion**: active/open state recomputed server-side on every click. Tab Panel is responsive: top strip on desktop, floating safe-area-aware bottom menu under 768px.
- **Dialog / Side Panel / Image Viewer**: server HTML loaded into `#modal-root` / `#panel-root` slots; closing swaps the slot empty (Esc + overlay click included); lightbox prev/next is server-side index.
- **Editor**: contenteditable with a formatting toolbar; syncs on blur/debounced input via `hx-vals="js:…"`, the server sanitizes to a strict tag whitelist (`internal/sanitize`) and answers with an OOB status bar — formatting survives reloads.
- **Sidebar**: grouped, filterable nav. The scroll container and filter input sit outside the swap unit, so list re-renders (server-side filtering, OOB active-state updates) never lose scroll or focus; item links `hx-include` the filter so the query survives navigation.
- **Dropdown**: native Popover API, zero JS; CSS anchor positioning with a centered fallback.

### Visual fundamentals

Every interactive element has hover / focus-visible / active / disabled states; iconography is an inline SVG set (`components/icons.templ`, stroke = currentColor); micro-motion is 120–250ms with `prefers-reduced-motion` honored; numbers use tabular figures where they align (tables, counters); overlays share one elevation language.

### Adding a component

1. `internal/ui/components/<name>.templ` — props struct + templ.
2. `static/css/components/<name>.css` + one `@import` line in `static/css/app.css`.
3. Entry in `internal/registry/registry.go` (sidebar + routing) and in `internal/play/registry.go` (playground whitelist; add its consts/types too).
4. Docs in `internal/docs/<name>.go` — commented snippets per example; `go test ./internal/play` renders every editable snippet, so API drift fails CI. Mark examples `ReadOnly` (with a curated preview in `internal/server/play.go`) when they need forms or handler state.

## Testing

Three tiers keep regressions hard to introduce:

| Tier | Command | What it guards |
|---|---|---|
| **Unit + golden** | `make test` | `internal/play` evaluator; every docs snippet parses/evaluates/renders (`golden_test.go`) |
| **Prop matrix** | `make test` | every optional prop, variant, size, disabled state, class-merge and attrs-passthrough of ~30 components, asserted against emitted markup via `play.Render` (`internal/play/matrix_test.go`, ~75 cases) |
| **Browser (e2e)** | `make test-e2e` | real htmx swaps, popovers, keyboard, cookies, and per-viewport responsiveness with playwright-go (`e2e/`, ~50 tests) |

`make test` is fast and browser-free (the e2e package is behind a `//go:build e2e` tag). `make test-e2e` self-bootstraps the chromium driver on first run (~150 MB; run `make install-e2e` once to pre-fetch, e.g. in CI).

**Why the gallery stays clean:** prop/variant coverage lives in the matrix tier (markup assertions, not a browser). Browser tests that need a non-gallery configuration *mount it through the playground* — fill an example's Code textarea and Run — so the docs never grow test-only examples. See `e2e/harness_test.go` `runSnippet`.

Browser tests avoid flakiness by principle: no sleeps (auto-waiting assertions only), `ReducedMotion` contexts, timed behavior (toast auto-dismiss) tested at 1s via a mounted snippet, and htmx `from:body` keyboard handlers driven through bounded retry helpers (`escapeToClose`) that mirror real use.

## Make targets

`vendor` (re-download pinned htmx) · `generate` (templ) · `build` · `run` · `dev` (watch + live-reload proxy on :7331) · `test` (fast) · `install-e2e` · `test-e2e` · `clean`
