package docs

var _ = register(ComponentDoc{
	Slug:        "board",
	Description: "Kanban-style responsive layout: fixed-width horizontally-scrolling lanes on desktop; below 768px the board stacks into a single column where each lane becomes a collapsible card group. Collapse is instant local state (a hidden checkbox) — no JS, no round trip.",
	Examples: []Example{
		{
			ID:    "board/kanban",
			Title: "Kanban board",
			Note:  "Resize below 768px: the lanes stack and each header becomes a tap target that collapses its group. On desktop, long columns scroll internally and the board scrolls horizontally.",
			Src: `// BoardColumn: ID (required — pairs the collapse toggle), Title,
//              Count (header badge; hidden when 0),
//              Collapsed (bool — start closed on mobile), Class, Attrs
// BoardTicket: any children; add hx-* Attrs for real actions.
@components.Board("", nil) {
	@components.BoardColumn(components.BoardColumnProps{ID: "col-todo", Title: "To do", Count: 3}) {
		@components.BoardTicket(nil) {
			<strong>Design login screen</strong>
			<p class="text-muted">Blocked on brand palette.</p>
			@components.Stack(components.StackProps{Row: true, Gap: 2, Align: "center"}) {
				@components.Badge(components.BadgeOutline, nil) {
					design
				}
				@components.Avatar(components.AvatarProps{Fallback: "AL", Size: "sm"})
			}
		}
		@components.BoardTicket(nil) {
			<strong>Rate-limit the API</strong>
			@components.Badge(components.BadgeDestructive, nil) {
				urgent
			}
		}
		@components.BoardTicket(nil) {
			<strong>Write onboarding email</strong>
			@components.Badge(components.BadgeSecondary, nil) {
				marketing
			}
		}
	}
	@components.BoardColumn(components.BoardColumnProps{ID: "col-doing", Title: "In progress", Count: 2}) {
		@components.BoardTicket(nil) {
			<strong>Migrate billing webhooks</strong>
			@components.Stack(components.StackProps{Row: true, Gap: 2, Align: "center"}) {
				@components.Badge(components.BadgeDefault, nil) {
					backend
				}
				@components.Avatar(components.AvatarProps{Fallback: "GH", Size: "sm"})
			}
		}
		@components.BoardTicket(nil) {
			<strong>Dark-mode audit</strong>
			@components.Avatar(components.AvatarProps{Fallback: "RP", Size: "sm"})
		}
	}
	@components.BoardColumn(components.BoardColumnProps{ID: "col-done", Title: "Done", Count: 1}) {
		@components.BoardTicket(nil) {
			<strong>Ship the docs playground</strong>
			@components.Badge(components.BadgeSuccess, nil) {
				shipped
			}
		}
	}
}`,
		},
		{
			ID:    "board/collapsed",
			Title: "Collapsed by default",
			Note:  "Collapsed only affects the mobile presentation — desktop lanes are always open. View this one at mobile width.",
			Src: `// Collapsed: true renders the group closed on first paint (mobile).
@components.Board("", nil) {
	@components.BoardColumn(components.BoardColumnProps{ID: "cc-active", Title: "Active", Count: 1}) {
		@components.BoardTicket(nil) {
			<strong>Currently doing this</strong>
		}
	}
	@components.BoardColumn(components.BoardColumnProps{ID: "cc-backlog", Title: "Backlog", Count: 2, Collapsed: true}) {
		@components.BoardTicket(nil) {
			<strong>Someday</strong>
		}
		@components.BoardTicket(nil) {
			<strong>Maybe</strong>
		}
	}
}`,
		},
		{
			ID:    "board/actions",
			Title: "Tickets with actions",
			Note:  "Movement and detail views are app logic: give BoardTicket hx-* attributes. This ticket opens the demo dialog; a real app would post to a /move endpoint and re-render both columns (OOB).",
			Src: `// Any hx-* works on a ticket — it is just an <article>.
@components.Board("", nil) {
	@components.BoardColumn(components.BoardColumnProps{ID: "ax-todo", Title: "To do", Count: 1}) {
		@components.BoardTicket(templ.Attributes{
			"hx-get":    "/demos/dialog/example",
			"hx-target": "#modal-root",
			"hx-swap":   "innerHTML",
			"role":      "button",
		}) {
			<strong>Click me — opens a dialog</strong>
			<p class="text-muted">A real board would open the ticket's detail view.</p>
		}
	}
}`,
		},
	},
})
