package server

import (
	"net/http"

	"github.com/a-h/templ"

	"story-board/internal/docs"
	"story-board/internal/registry"
	"story-board/internal/ui/demos"
)

// demoRenderers maps a component slug to its demo page. Demos with server
// state read it from the request (query params).
var demoRenderers = map[string]func(r *http.Request) templ.Component{
	"button":      static(demos.ButtonDemo),
	"input":       static(demos.InputDemo),
	"textarea":    static(demos.TextareaDemo),
	"select":      static(demos.SelectDemo),
	"checkbox":    static(demos.CheckboxDemo),
	"radio-group": static(demos.RadioGroupDemo),
	"switch":      static(demos.SwitchDemo),
	"field":       static(demos.FieldDemo),
	"form":        static(demos.FormDemo),
	"content-editable": func(r *http.Request) templ.Component {
		html, words, chars := currentEditorContent()
		return demos.EditorDemo(html, words, chars)
	},

	"layout":    static(demos.LayoutDemo),
	"card":      static(demos.CardDemo),
	"separator": static(demos.SeparatorDemo),

	"badge":        static(demos.BadgeDemo),
	"alert":        static(demos.AlertDemo),
	"avatar":       static(demos.AvatarDemo),
	"skeleton":     static(demos.SkeletonDemo),
	"progress":     static(demos.ProgressDemo),
	"breadcrumb":   static(demos.BreadcrumbDemo),
	"image-viewer": static(demos.ImageViewerDemo),
	"table": func(r *http.Request) templ.Component {
		return demos.TableDemo(tableState(r))
	},

	"dialog":     static(demos.DialogDemo),
	"side-panel": static(demos.SidePanelDemo),
	"dropdown":   static(demos.DropdownDemo),
	"toast":      static(demos.ToastDemo),

	"sidebar": static(demos.SidebarDemo),
	"tabs": func(r *http.Request) templ.Component {
		return demos.TabsDemo("account")
	},
	"tab-panel": func(r *http.Request) templ.Component {
		return demos.TabPanelDemo("overview")
	},
	"accordion": func(r *http.Request) templ.Component {
		return demos.AccordionDemo(nil)
	},
	"pagination": static(demos.PaginationDemo),
}

// static adapts a parameterless demo to the renderer signature.
func static(c func() templ.Component) func(*http.Request) templ.Component {
	return func(*http.Request) templ.Component { return c() }
}

// lookupRegistryName returns the display name for a slug.
func lookupRegistryName(slug string) (string, bool) {
	c, ok := registry.Lookup(slug)
	return c.Name, ok
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	s.renderPage(w, r, "", "Components", demos.Index())
}

func (s *Server) handleComponent(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	c, ok := registry.Lookup(slug)
	if !ok {
		s.renderNotFound(w, r)
		return
	}
	// Registered docs (live playground pages) take precedence over the
	// legacy static demos.
	if doc, ok := docs.ForComponent(slug); ok {
		s.renderPage(w, r, slug, c.Name, docsPageFor(r, doc))
		return
	}
	render, ok := demoRenderers[slug]
	if !ok {
		s.renderNotFound(w, r)
		return
	}
	s.renderPage(w, r, slug, c.Name, render(r))
}

func (s *Server) renderNotFound(w http.ResponseWriter, r *http.Request) {
	// Headers must be set before the status is written.
	w.Header().Set("Vary", "HX-Request")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	s.renderPage(w, r, "", "Not found", demos.NotFound())
}
