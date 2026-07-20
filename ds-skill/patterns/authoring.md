# Adding a component & writing playground docs

## Checklist for a new component

1. **Templ** — `internal/ui/components/<name>.templ`: `XxxProps` struct (with `Class string`, `Attrs templ.Attributes`) + templ func. Add a doc comment describing behavior. Run `templ generate`.
2. **CSS** — `static/css/components/<name>.css` (BEM-lite classes, tokens only) **+ one `@import` line in `static/css/app.css`** (easy to forget; without it the CSS never loads).
3. **Registries** — add to `internal/registry/registry.go` (sidebar + routing, pick a Group) **and** `internal/play/registry.go` (playground whitelist: `Registry` entry — usually `propsEntry(components.Xxx)` — plus its props type in `Types` and any enum constants in `Consts`).
4. **Docs** — `internal/docs/<name>.go`: `var _ = register(docs.ComponentDoc{Slug, Description, Examples})`. `go test ./internal/play` renders every editable snippet, so API drift fails CI.
5. **Tests** — add prop-matrix cases in `internal/play/matrix_test.go` (markup assertions via `play.Render`); browser behavior, if any, in `e2e/` (mount non-gallery configurations through the playground — see `runSnippet` in `e2e/harness_test.go` — instead of adding test-only doc examples).

## Playground snippet grammar (`internal/play/scan.go`)

```
snippet := { node }
node    := comment | block | text
comment := "//" …EOL                     (only at line start)
block   := "@components.Name(" args ")" [ "{" { node } "}" ]
text    := inert markup (sanitized, whitelisted tags, class attr only)
```

Rules:
- Args are parsed with `go/parser` and evaluated by reflection against the whitelist — **literals only**, only interpreted `"…"` strings (snippets are backquoted Go literals in docs files, so no backticks ever).
- Only names in `play.Registry` are callable; only types in `play.Types` and constants in `play.Consts` resolve.
- Comment conventions (documented in `internal/docs/docs.go`): enum fields list every option pipe-separated; unused fields get one `// Also available: …` line; inline nudges go after the field.

## Security policy (`internal/play/policy.go`)

Snippets/attrs reject: `on*` / `hx-on*` handlers, `style` / `srcdoc` / `formaction`, `javascript:`/`data:`/`vbscript:` URLs, `js:` hx-vals. URL-ish attrs (`hx-get/post/…`, `href`, `src`) must be same-origin paths starting with `/`. `ID`/`For`/URL props are validated after struct build.

## Deliberately not playground-whitelisted

`Dialog`, `SidePanel`, `ImageLightbox` (fullscreen overlays — docs demo their *open triggers* instead) and `Editor` (renders raw HTML). Their examples use `ReadOnly: true` with a curated live preview wired in `readOnlyPreviews` in `internal/server/play.go`. Use the same approach for any example that needs handler state or forms.

## The Playground component itself

`components.Playground` (`internal/ui/components/playground.templ`) is docs infrastructure — the Preview/Code tab pair (`PlaygroundProps{ID, ExampleID, Title, Note, Tab, Src, Modified, ReadOnly, Preview, Class}`; `PlaygroundError(msg)` for eval failures), driven by `POST /play/{slug}/{example}` (`internal/server/play.go`). Ctrl/⌘+Enter runs a snippet. Don't reach for it in app UI.
