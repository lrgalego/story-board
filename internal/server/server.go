// Package server wires the std-lib HTTP server: routes, rendering, and
// the storybook demo handlers.
package server

import (
	"net/http"
	"time"

	"story-board/internal/theme"
)

type Server struct {
	mux *http.ServeMux
}

func New() *Server {
	s := &Server{mux: http.NewServeMux()}

	s.mux.HandleFunc("GET /{$}", s.handleIndex)
	s.mux.HandleFunc("GET /components/{slug}", s.handleComponent)
	s.mux.HandleFunc("GET /sidebar", s.handleSidebarFilter)
	s.mux.HandleFunc("POST /play/{slug}/{example}", s.handlePlay)
	s.mux.HandleFunc("GET /demos/sidebar", s.handleDemoSidebarFilter)
	s.mux.HandleFunc("POST /theme/toggle", s.handleThemeToggle)

	// Overlay slots: closing = swapping the slot back to empty.
	s.mux.HandleFunc("GET /modal/close", handleEmpty)
	s.mux.HandleFunc("GET /panel/close", handleEmpty)
	s.mux.HandleFunc("GET /toasts/dismiss", handleEmpty)

	// Stateful demos.
	s.mux.HandleFunc("POST /demos/form/submit", s.handleFormSubmit)
	s.mux.HandleFunc("GET /demos/table", s.handleTableDemo)
	s.mux.HandleFunc("GET /demos/tabs", s.handleTabsDemo)
	s.mux.HandleFunc("GET /demos/tab-panel", s.handleTabPanelDemo)
	s.mux.HandleFunc("GET /demos/accordion", s.handleAccordionDemo)
	s.mux.HandleFunc("POST /demos/toast/trigger", s.handleToastTrigger)
	s.mux.HandleFunc("GET /demos/dialog/example", s.handleDialogExample)
	s.mux.HandleFunc("POST /demos/dialog/submit", s.handleDialogSubmit)
	s.mux.HandleFunc("GET /demos/panel/example", s.handlePanelExample)
	s.mux.HandleFunc("GET /demos/viewer", s.handleImageViewer)
	s.mux.HandleFunc("POST /demos/editable/save", s.handleEditableSave)

	s.mux.Handle("GET /static/", http.StripPrefix("/static/", cacheStatic(http.FileServer(http.Dir("static")))))

	return s
}

func (s *Server) Handler() http.Handler {
	return theme.Middleware(s.mux)
}

func handleEmpty(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func cacheStatic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// no-cache = revalidate every request, not "don't cache": the
		// file server answers unchanged files with 304 via Last-Modified,
		// so this stays fast while never serving stale CSS during
		// active development.
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleThemeToggle(w http.ResponseWriter, r *http.Request) {
	next := theme.Dark
	if theme.IsDark(r.Context()) {
		next = theme.Light
	}
	http.SetCookie(w, &http.Cookie{
		Name:     theme.CookieName,
		Value:    next,
		Path:     "/",
		MaxAge:   int((365 * 24 * time.Hour).Seconds()),
		SameSite: http.SameSiteLaxMode,
	})
	// Full reload so the whole document re-renders with the new theme.
	w.Header().Set("HX-Refresh", "true")
	w.WriteHeader(http.StatusOK)
}
