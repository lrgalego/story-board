# Editor (content-editable)

A rich-text editing surface built on `contenteditable`: formatting toolbar, prose typography, and server-synced content. The content div posts its HTML on blur and while typing (`hx-trigger="blur, input delay:1500ms"`), the server sanitizes to a strict tag whitelist and persists, so formatting survives reloads.

## API

```go
type EditorProps struct {
	ID          string
	ContentHTML string // MUST already be sanitized server-side
	Placeholder string
	URL         string // save endpoint; receives form value "content" (HTML)
	Class       string
	Attrs       templ.Attributes
}
```

Children render in the editor footer (e.g. a word/character-count status).

## Examples

```templ
@components.Editor(components.EditorProps{
	ID:          "demo-editor",
	ContentHTML: contentHTML, // from sanitize.HTML(saved)
	Placeholder: "Write something…",
	URL:         "/demos/editable/save",
}) {
	@EditorStatus(words, chars, false, false) // OOB unit the handler re-renders
}
```

Save handler sanitizes before persisting and returns the OOB status fragment:

```go
func (s *Server) handleEditableSave(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	content := r.PostFormValue("content")
	if len(content) > 20000 {
		content = content[:20000]
	}
	clean := sanitize.HTML(content) // never trust the posted HTML
	// ...persist clean...
	text := sanitize.Text(clean)
	renderFragments(w, r, demos.EditorStatus(countWords(text), len([]rune(text)), true, true))
}
```

## Gotchas

- `ContentHTML` is emitted with `templ.Raw` — it MUST be pre-sanitized (`sanitize.HTML`) or you ship an XSS hole. Re-sanitize every save on the server; never trust the posted `content`.
- The toolbar uses the browser's native `execCommand` via inline script — the one component in this library that emits inline JS. This is selection-local UI state only.
- The Editor is not whitelisted in the docs playground (`ReadOnly` example): because `ContentHTML` renders raw HTML, its snippet cannot be edited/run in the playground.

Source: internal/ui/components/editor.templ · CSS: static/css/components/editor.css
