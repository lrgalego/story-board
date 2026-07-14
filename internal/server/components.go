package server

import (
	"net/http"

	"story-board/internal/docs"
	"story-board/internal/registry"
	"story-board/internal/ui/demos"
)

// lookupRegistryName returns the display name for a slug.
func lookupRegistryName(slug string) (string, bool) {
	c, ok := registry.Lookup(slug)
	return c.Name, ok
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	s.renderPage(w, r, "", "Components", demos.Index())
}

// handleComponent renders a component's documentation page: intro plus a
// live playground per registered example.
func (s *Server) handleComponent(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	c, ok := registry.Lookup(slug)
	if !ok {
		s.renderNotFound(w, r)
		return
	}
	doc, ok := docs.ForComponent(slug)
	if !ok {
		s.renderNotFound(w, r)
		return
	}
	s.renderPage(w, r, slug, c.Name, docsPageFor(r, doc))
}

func (s *Server) renderNotFound(w http.ResponseWriter, r *http.Request) {
	// Headers must be set before the status is written.
	w.Header().Set("Vary", "HX-Request")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	s.renderPage(w, r, "", "Not found", demos.NotFound())
}
