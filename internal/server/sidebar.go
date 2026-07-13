package server

import (
	"net/http"

	"story-board/internal/registry"
	"story-board/internal/ui/components"
	"story-board/internal/ui/demos"
)

// shellSidebar builds the storybook's Sidebar props from the registry.
func shellSidebar(activeSlug, query string) components.SidebarProps {
	var groups []components.SidebarGroup
	for _, name := range registry.Groups() {
		g := components.SidebarGroup{Label: name}
		for _, c := range registry.ByGroup(name) {
			g.Items = append(g.Items, components.SidebarItem{
				Label:  c.Name,
				Href:   "/components/" + c.Slug,
				Active: c.Slug == activeSlug,
			})
		}
		groups = append(groups, g)
	}
	return components.SidebarProps{
		ID:         "sb",
		Groups:     groups,
		Query:      query,
		FilterURL:  "/sidebar",
		FilterVals: `{"active":"` + activeSlug + `"}`,
		Target:     "#main",
		PushURL:    true,
	}
}

// handleSidebarFilter re-renders the shell sidebar's list for ?q=.
// The active slug rides along so highlighting survives filtering.
func (s *Server) handleSidebarFilter(w http.ResponseWriter, r *http.Request) {
	p := shellSidebar(r.URL.Query().Get("active"), r.URL.Query().Get("q"))
	renderFragments(w, r, components.SidebarNav(p))
}

// handleDemoSidebarFilter serves the sidebar demo instance's filter.
func (s *Server) handleDemoSidebarFilter(w http.ResponseWriter, r *http.Request) {
	renderFragments(w, r, demos.SidebarNavFragment(r.URL.Query().Get("q")))
}
