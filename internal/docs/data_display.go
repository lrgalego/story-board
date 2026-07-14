package docs

var _ = register(ComponentDoc{
	Slug:        "table",
	Description: "Composable table primitives, plus server-state sorting and pagination helpers.",
	Examples: []Example{
		{
			ID:    "table/static",
			Title: "Composition",
			Note:  "The slot components mirror HTML table structure; the wrapper adds horizontal scrolling on overflow.",
			Src: `// Table(attrs) wraps: TableHeader/TableBody > TableRow > TableHead/TableCell
// Also: TableCaption (renders below the table)
@components.Table(nil) {
	@components.TableHeader() {
		@components.TableRow(nil) {
			@components.TableHead(nil) {
				Name
			}
			@components.TableHead(nil) {
				Role
			}
			@components.TableHead(nil) {
				Status
			}
		}
	}
	@components.TableBody() {
		@components.TableRow(nil) {
			@components.TableCell(nil) {
				Ada Lovelace
			}
			@components.TableCell(nil) {
				Engineer
			}
			@components.TableCell(nil) {
				@components.Badge(components.BadgeSuccess, nil) {
					active
				}
			}
		}
		@components.TableRow(nil) {
			@components.TableCell(nil) {
				Alan Turing
			}
			@components.TableCell(nil) {
				Researcher
			}
			@components.TableCell(nil) {
				@components.Badge(components.BadgeOutline, nil) {
					inactive
				}
			}
		}
	}
	@components.TableCaption() {
		Two of the greats.
	}
}`,
		},
		{
			ID:       "table/interactive",
			Title:    "Server-side sorting and pagination",
			Note:     "Live — sort columns and page through. The state (sort, dir, page) is handler-computed from query params, so this example's code is read-only; it mirrors internal/ui/demos/table.templ.",
			ReadOnly: true,
			Src: `// SortableHead renders a column header as an hx-get sort link; the
// handler recomputes TableState and re-renders the whole fragment.
@components.Table(nil) {
	@components.TableHeader() {
		@components.TableRow(nil) {
			@components.SortableHead(components.SortableHeadProps{
				Label: "Name", Column: "name",
				Sort: s.Sort, Dir: s.Dir,          // current state
				URL: "/demos/table", Target: "#table-demo",
			})
			// … more SortableHead columns …
		}
	}
	@components.TableBody() {
		for _, p := range s.Rows {
			// … cells from the current page of rows …
		}
	}
}
@components.Pagination(components.PaginationProps{
	Page: s.Page, TotalPages: s.TotalPages,
	URL: "/demos/table", Extra: "&sort=" + s.Sort + "&dir=" + s.Dir,
	Target: "#table-demo", PushURL: true,
})`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "accordion",
	Description: "The set of open items is server state, carried in ?open= query params — every toggle re-renders the component.",
	Examples: []Example{
		{
			ID:       "accordion/basic",
			Title:    "Server-state accordion",
			Note:     "Live — toggle away. Item bodies are templ components (not expressible as snippet literals), so this code is read-only; it mirrors internal/ui/demos/nav.templ.",
			ReadOnly: true,
			Src: `// AccordionItem.Body is any templ.Component. Open lists the open
// item values; Multiple allows several at once.
@components.Accordion(components.AccordionProps{
	ID: "demo-accordion",
	Items: []components.AccordionItem{
		{Value: "item-1", Title: "Is the open state on the server?", Body: accordionBody1()},
		{Value: "item-2", Title: "Does it support multiple open items?", Body: accordionBody2()},
	},
	Open:     open,            // from ?open= query params
	URL:      "/demos/accordion",
	Multiple: true,
})`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "form",
	Description: "The out-of-band validation pattern: the form posts with hx-swap=\"none\" and the server answers only with hx-swap-oob Field fragments — invalid fields re-render in place (values preserved), a valid submit resets them and fires a toast.",
	Examples: []Example{
		{
			ID:       "form/oob",
			Title:    "Sign-up with OOB validation",
			Note:     "Live — submit it empty, then fix it. Field IDs couple to the handler, so this code is read-only; it mirrors internal/ui/demos/form.templ.",
			ReadOnly: true,
			Src: `// Each field templ is shared by the initial render and the handler's
// OOB responses (oob=true), so markup can never drift.
templ SignupEmailField(v SignupValues, e SignupErrors, oob bool) {
	@components.Field(components.FieldProps{
		ID: "field-email", Label: "Email", For: "signup-email",
		Error: e.Email, Help: "We never share it.", OOB: oob,
	}) {
		@components.Input(components.InputProps{
			ID: "signup-email", Type: "email", Name: "email",
			Value: v.Email, Invalid: e.Email != "",
		})
	}
}

// The form itself:
<form hx-post="/demos/form/submit" hx-swap="none" novalidate>
	@SignupNameField(values, errors, false)
	@SignupEmailField(values, errors, false)
	// … the handler re-renders these same templs with oob=true …
</form>`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "content-editable",
	Description: "A rich-text editing surface built on contenteditable: formatting toolbar, prose typography, and server-synced content — the server sanitizes to a strict tag whitelist, so formatting survives reloads.",
	Examples: []Example{
		{
			ID:       "content-editable/editor",
			Title:    "Editor",
			Note:     "Live — format something, click away, reload the page. ContentHTML renders pre-sanitized HTML, so this code is read-only; it mirrors internal/ui/demos/overlay.templ.",
			ReadOnly: true,
			Src: `// EditorProps: ID, ContentHTML (MUST be sanitized server-side),
// Placeholder, URL (save endpoint receiving form value "content").
// Children render in the footer next to the word/char counts.
@components.Editor(components.EditorProps{
	ID:          "demo-editor",
	ContentHTML: contentHTML, // from sanitize.HTML(saved)
	Placeholder: "Write something…",
	URL:         "/demos/editable/save",
}) {
	@EditorStatus(words, chars, false, false) // OOB unit the handler re-renders
}`,
		},
	},
})
