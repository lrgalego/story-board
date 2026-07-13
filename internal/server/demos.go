package server

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"

	"story-board/internal/sanitize"
	"story-board/internal/ui/components"
	"story-board/internal/ui/demos"
)

// ---------------------------------------------------------------- form

func (s *Server) handleFormSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	v := demos.SignupValues{
		Name:  strings.TrimSpace(r.PostFormValue("name")),
		Email: strings.TrimSpace(r.PostFormValue("email")),
		Plan:  r.PostFormValue("plan"),
		Terms: r.PostFormValue("terms") != "",
	}
	var e demos.SignupErrors
	valid := true
	if len(v.Name) < 2 {
		e.Name = "Name must be at least 2 characters."
		valid = false
	}
	if !strings.Contains(v.Email, "@") || strings.HasPrefix(v.Email, "@") || strings.HasSuffix(v.Email, "@") {
		e.Email = "Enter a valid email address."
		valid = false
	}
	if v.Plan == "" {
		e.Plan = "Choose a plan."
		valid = false
	}
	if !v.Terms {
		e.Terms = "You must accept the terms."
		valid = false
	}

	if valid {
		// Reset every field OOB and confirm with a toast.
		empty := demos.SignupValues{}
		none := demos.SignupErrors{}
		renderFragments(w, r,
			demos.SignupNameField(empty, none, true),
			demos.SignupEmailField(empty, none, true),
			demos.SignupPlanField(empty, none, true),
			demos.SignupTermsField(empty, none, true),
			components.Toast(components.ToastProps{
				Variant:     components.ToastSuccess,
				Title:       "Account created",
				Description: "Welcome, " + v.Name + "! (Not really — this is a demo.)",
				OOB:         true,
			}),
		)
		return
	}

	// Re-render every field OOB: invalid ones gain errors, valid ones keep
	// their submitted values (and lose any stale error).
	renderFragments(w, r,
		demos.SignupNameField(v, e, true),
		demos.SignupEmailField(v, e, true),
		demos.SignupPlanField(v, e, true),
		demos.SignupTermsField(v, e, true),
	)
}

// ---------------------------------------------------------------- table

func tableState(r *http.Request) demos.TableState {
	const perPage = 8

	sortCol := r.URL.Query().Get("sort")
	switch sortCol {
	case "name", "email", "role":
	default:
		sortCol = "name"
	}
	dir := r.URL.Query().Get("dir")
	if dir != "desc" {
		dir = "asc"
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))

	rows := make([]demos.Person, len(demos.TablePeople))
	copy(rows, demos.TablePeople)
	sort.SliceStable(rows, func(i, j int) bool {
		var a, b string
		switch sortCol {
		case "email":
			a, b = rows[i].Email, rows[j].Email
		case "role":
			a, b = rows[i].Role, rows[j].Role
		default:
			a, b = rows[i].Name, rows[j].Name
		}
		if dir == "desc" {
			return a > b
		}
		return a < b
	})

	total := len(rows)
	totalPages := (total + perPage - 1) / perPage
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}
	start := (page - 1) * perPage
	end := min(start+perPage, total)

	return demos.TableState{
		Rows:       rows[start:end],
		Sort:       sortCol,
		Dir:        dir,
		Page:       page,
		TotalPages: totalPages,
		Total:      total,
	}
}

func (s *Server) handleTableDemo(w http.ResponseWriter, r *http.Request) {
	state := tableState(r)
	if isHX(r) {
		renderFragments(w, r, demos.TableDemoFragment(state))
		return
	}
	// Deep link: render the full storybook page at this state.
	s.renderPage(w, r, "table", "Table", demos.TableDemo(state))
}

// ---------------------------------------------------------------- tabs / accordion

func (s *Server) handleTabsDemo(w http.ResponseWriter, r *http.Request) {
	active := r.URL.Query().Get("tab")
	if active == "" {
		active = "account"
	}
	if isHX(r) {
		renderFragments(w, r, demos.TabsFragment(active))
		return
	}
	s.renderPage(w, r, "tabs", "Tabs", demos.TabsDemo(active))
}

func (s *Server) handleTabPanelDemo(w http.ResponseWriter, r *http.Request) {
	active := r.URL.Query().Get("tab")
	if active == "" {
		active = "overview"
	}
	if isHX(r) {
		renderFragments(w, r, demos.TabPanelFragment(active))
		return
	}
	s.renderPage(w, r, "tab-panel", "Tab Panel", demos.TabPanelDemo(active))
}

func (s *Server) handleAccordionDemo(w http.ResponseWriter, r *http.Request) {
	var open []string
	for _, v := range r.URL.Query()["open"] {
		if v != "" {
			open = append(open, v)
		}
	}
	if isHX(r) {
		renderFragments(w, r, demos.AccordionFragment(open))
		return
	}
	s.renderPage(w, r, "accordion", "Accordion", demos.AccordionDemo(open))
}

// ---------------------------------------------------------------- overlays

func (s *Server) handleToastTrigger(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	variant := components.ToastVariant(r.PostFormValue("variant"))
	title := r.PostFormValue("title")
	desc := "Rendered on the server, delivered out-of-band."
	if title == "" {
		switch variant {
		case components.ToastSuccess:
			title = "Deploy finished"
		case components.ToastDestructive:
			title = "Build failed"
			desc = "The server decided this one is bad news."
		default:
			title = "Notification"
		}
	}
	renderFragments(w, r, components.Toast(components.ToastProps{
		Variant:     variant,
		Title:       title,
		Description: desc,
		OOB:         true,
	}))
}

func (s *Server) handleDialogExample(w http.ResponseWriter, r *http.Request) {
	renderFragments(w, r, demos.DialogExample())
}

func (s *Server) handleDialogSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.PostFormValue("project"))
	if errMsg := validateProjectName(name); errMsg != "" {
		renderFragments(w, r, demos.DialogNameField(name, errMsg, true))
		return
	}
	// Valid: close the modal OOB and confirm with a toast.
	renderFragments(w, r,
		demos.CloseModalOOB(),
		components.Toast(components.ToastProps{
			Variant:     components.ToastSuccess,
			Title:       "Project created",
			Description: name + " is ready.",
			OOB:         true,
		}),
	)
}

func validateProjectName(name string) string {
	if name == "" {
		return "A name is required."
	}
	for _, c := range name {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' {
			continue
		}
		return "Only lowercase letters, digits and dashes."
	}
	return ""
}

func (s *Server) handlePanelExample(w http.ResponseWriter, r *http.Request) {
	side := r.URL.Query().Get("side")
	if side != "left" {
		side = "right"
	}
	renderFragments(w, r, demos.PanelExample(side))
}

func (s *Server) handleImageViewer(w http.ResponseWriter, r *http.Request) {
	idx, _ := strconv.Atoi(r.URL.Query().Get("img"))
	if idx < 0 {
		idx = 0
	}
	if idx >= len(demos.ViewerImages) {
		idx = len(demos.ViewerImages) - 1
	}
	renderFragments(w, r, components.ImageLightbox(components.ImageLightboxProps{
		Images: demos.ViewerImages,
		Index:  idx,
		URL:    "/demos/viewer",
	}))
}

// ---------------------------------------------------------------- editor

// editorContent is the in-memory "persistence" behind the editor demo.
// Always stored sanitized.
var (
	editorMu      sync.RWMutex
	editorContent = "This note lives on the <b>server</b>. Format me with the toolbar, click away, then reload the page — the formatting survives because the server persists sanitized HTML."
)

func countWords(text string) int {
	return len(strings.Fields(text))
}

func (s *Server) handleEditableSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	content := r.PostFormValue("content")
	if len(content) > 20000 {
		content = content[:20000]
	}
	clean := sanitize.HTML(content)
	editorMu.Lock()
	editorContent = clean
	editorMu.Unlock()

	text := sanitize.Text(clean)
	renderFragments(w, r, demos.EditorStatus(countWords(text), len([]rune(text)), true, true))
}

func currentEditorContent() (html string, words, chars int) {
	editorMu.RLock()
	defer editorMu.RUnlock()
	text := sanitize.Text(editorContent)
	return editorContent, countWords(text), len([]rune(text))
}
