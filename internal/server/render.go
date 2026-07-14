package server

import (
	"net/http"

	"github.com/a-h/templ"

	"story-board/internal/ui/layout"
)

// isHX reports whether this request came from htmx (excluding boosted
// full-page navigations, which want the full document).
func isHX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-Boosted") != "true"
}

// renderPage writes a storybook page. htmx requests get the bare content
// fragment plus an OOB sidebar re-render (so the active item is always
// server-controlled); direct navigations get the full document.
func (s *Server) renderPage(w http.ResponseWriter, r *http.Request, activeSlug, title string, content templ.Component, oob ...templ.Component) {
	w.Header().Set("Vary", "HX-Request")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	ctx := r.Context()
	sidebar := shellSidebar(activeSlug, r.URL.Query().Get("q"))
	if isHX(r) {
		if err := content.Render(ctx, w); err != nil {
			return
		}
		// Swap the whole shell-sidebar wrapper: updates the active item
		// AND resets the mobile nav-open checkbox so the fullscreen menu
		// closes after selection.
		layout.ShellSidebar(sidebar, true).Render(ctx, w)
		for _, c := range oob {
			c.Render(ctx, w)
		}
		return
	}
	layout.Base(title, layout.Shell(sidebar, content)).Render(ctx, w)
}

// renderFragments writes bare components with no layout — for handlers
// that only answer htmx requests (OOB responses, overlay content, ...).
func renderFragments(w http.ResponseWriter, r *http.Request, components ...templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	for _, c := range components {
		c.Render(r.Context(), w)
	}
}
