package server

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"

	"story-board/internal/docs"
	"story-board/internal/play"
	"story-board/internal/ui/components"
	"story-board/internal/ui/demos"
)

// readOnlyPreviews supplies curated previews for examples whose snippet
// cannot be evaluated (forms, handler-computed state, templ.Component
// fields). Keyed by example ID. The previews reuse the same demo
// fragments the /demos/* endpoints render, so they are fully live.
// Populated in init to break the readOnlyPreviews → buildPlayground →
// renderSnippet initialization cycle (the nested playground preview).
var readOnlyPreviews map[string]func(r *http.Request) templ.Component

func init() {
	readOnlyPreviews = map[string]func(r *http.Request) templ.Component{
		"table/interactive": func(r *http.Request) templ.Component {
			return demos.TableDemoFragment(tableState(r))
		},
		"accordion/basic": func(r *http.Request) templ.Component {
			return demos.AccordionFragment(nil)
		},
		"form/oob": func(r *http.Request) templ.Component {
			return demos.SignupCard()
		},
		"content-editable/editor": func(r *http.Request) templ.Component {
			html, words, chars := currentEditorContent()
			return demos.EditorPreview(html, words, chars)
		},
		"dialog/content": func(r *http.Request) templ.Component {
			return demos.DialogContentPreview()
		},
		// A playground inside a playground: the meta page's preview is
		// the button page's first example, fully functional.
		"playground/registering": func(r *http.Request) templ.Component {
			if ex, ok := docs.Lookup("button/variants"); ok {
				return components.Playground(buildPlayground(r, ex, ex.Src, "preview"))
			}
			return components.PlaygroundError("button/variants example not found")
		},
	}
}

// buildPlayground assembles one playground fragment: evaluates the
// snippet (or fetches the curated preview) when the preview tab is
// showing.
func buildPlayground(r *http.Request, ex docs.Example, src, tab string) components.PlaygroundProps {
	if tab != "code" {
		tab = "preview"
	}
	if strings.TrimSpace(src) == "" {
		src = ex.Src
	}
	p := components.PlaygroundProps{
		ID:        "pg-" + strings.ReplaceAll(ex.ID, "/", "-"),
		ExampleID: ex.ID,
		Title:     ex.Title,
		Note:      ex.Note,
		Tab:       tab,
		Src:       src,
		Modified:  strings.TrimSpace(src) != strings.TrimSpace(ex.Src),
		ReadOnly:  ex.ReadOnly,
	}
	if tab == "preview" {
		p.Preview = renderSnippet(r, ex, src)
	}
	return p
}

func renderSnippet(r *http.Request, ex docs.Example, src string) templ.Component {
	if ex.ReadOnly {
		if fn, ok := readOnlyPreviews[ex.ID]; ok {
			return fn(r)
		}
		return components.PlaygroundError("this example has no live preview")
	}
	html, err := play.Render(r.Context(), src)
	if err != nil {
		return components.PlaygroundError(err.Error())
	}
	return templ.Raw(html)
}

// handlePlay re-renders a playground fragment: tab switches, Run, Reset.
func (s *Server) handlePlay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("slug") + "/" + r.PathValue("example")
	ex, ok := docs.Lookup(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	src := r.PostFormValue("src")
	if r.URL.Query().Get("reset") == "1" || ex.ReadOnly {
		src = ex.Src
	}
	p := buildPlayground(r, ex, src, r.URL.Query().Get("tab"))
	renderFragments(w, r, components.Playground(p))
}

// docsPageFor renders a registered ComponentDoc as a documentation page.
// Components gain the playground UI simply by registering docs — the
// static demoRenderers entry becomes a fallback.
func docsPageFor(r *http.Request, doc docs.ComponentDoc) templ.Component {
	name := doc.Slug
	if c, ok := lookupRegistryName(doc.Slug); ok {
		name = c
	}
	playgrounds := make([]templ.Component, len(doc.Examples))
	for i, ex := range doc.Examples {
		playgrounds[i] = components.Playground(buildPlayground(r, ex, ex.Src, "preview"))
	}
	return demos.DocsPage(name, doc.Description, playgrounds)
}
