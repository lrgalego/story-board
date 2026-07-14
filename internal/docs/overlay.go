package docs

var _ = register(ComponentDoc{
	Slug:        "toast",
	Description: "Server-rendered notifications. With OOB set, any handler appends a Toast to its response and htmx inserts it into the fixed #toast-region — regardless of what the main swap targets. A countdown bar mirrors the auto-dismiss timer.",
	Examples: []Example{
		{
			ID:    "toast/static",
			Title: "Anatomy",
			Note:  "Rendered inline (OOB off) so you can see it. The dismiss timer is real — it disappears after DurationSec.",
			Src: `// Variant: ToastDefault | ToastSuccess | ToastDestructive
// DurationSec defaults to 5. OOB: true delivers it to #toast-region.
@components.Toast(components.ToastProps{
	Variant:     components.ToastSuccess,
	Title:       "Deploy finished",
	Description: "Rendered on the server, delivered out-of-band.",
	DurationSec: 60, // long timer so this preview sticks around
})`,
		},
		{
			ID:    "toast/trigger",
			Title: "Triggered from the server",
			Note:  "The real pattern: post with hx-swap=none; the response body is only the OOB toast. Try it.",
			Src: `// The endpoint renders Toast(...{OOB: true}) and nothing else.
@components.Stack(components.StackProps{Row: true, Wrap: true, Gap: 3}) {
	@components.Button(components.ButtonProps{Variant: components.ButtonOutline, Attrs: templ.Attributes{
		"hx-post": "/demos/toast/trigger",
		"hx-vals": "{\"variant\":\"success\"}",
		"hx-swap": "none",
	}}) {
		Success toast
	}
	@components.Button(components.ButtonProps{Variant: components.ButtonOutline, Attrs: templ.Attributes{
		"hx-post": "/demos/toast/trigger",
		"hx-vals": "{\"variant\":\"destructive\"}",
		"hx-swap": "none",
	}}) {
		Destructive toast
	}
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "dropdown",
	Description: "Menu on the native Popover API: light dismiss (outside click, Esc) with zero JavaScript. Anchored to its trigger on desktop; presents as a bottom sheet below 768px.",
	Examples: []Example{
		{
			ID:    "dropdown/basic",
			Title: "Composition",
			Note:  "Trigger and Content pair through the id. Items are buttons — give them htmx attrs to make them do things.",
			Src: `// DropdownTrigger takes positional args: (forID, class, attrs).
// DropdownProps: ID (must match forID), Align: "start" | "end"
@components.DropdownTrigger("docs-menu", "btn btn--outline", nil) {
	Open menu
	@components.IconChevronDown()
}
@components.DropdownContent(components.DropdownProps{ID: "docs-menu"}) {
	@components.DropdownLabel() {
		My account
	}
	@components.DropdownItem(nil) {
		Profile
	}
	@components.DropdownItem(nil) {
		Billing
	}
	@components.DropdownSeparator()
	@components.DropdownItem(templ.Attributes{
		"hx-post": "/demos/toast/trigger",
		"hx-vals": "{\"title\":\"Logged out\"}",
		"hx-swap": "none",
	}) {
		Log out (fires a toast)
	}
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "dialog",
	Description: "Server-rendered modal loaded into the global #modal-root slot. Opening is any hx-get targeting the slot; closing (X, overlay, Esc) swaps it empty. Forms inside validate out-of-band — a valid submit closes the modal OOB and fires a toast.",
	Examples: []Example{
		{
			ID:    "dialog/trigger",
			Title: "Opening a dialog",
			Note:  "This is live — the button loads the demo dialog into #modal-root. Submit an invalid name to see OOB errors inside the modal.",
			Src: `// Any element can open a dialog: hx-get an endpoint that renders
// Dialog(...) and target #modal-root (mounted once in the base layout).
@components.Button(components.ButtonProps{Attrs: templ.Attributes{
	"hx-get":    "/demos/dialog/example",
	"hx-target": "#modal-root",
	"hx-swap":   "innerHTML",
}}) {
	Open dialog
}`,
		},
		{
			ID:    "dialog/content",
			Title: "Dialog content (server side)",
			Note:  "What the endpoint renders. Mirrored from internal/ui/demos/overlay.templ — fullscreen overlays are not evaluated inline, so this code is read-only; use the example above to see it live.",
			ReadOnly: true,
			Src: `// DialogProps: Title, Description, Class, Attrs.
// DialogClose() renders a close control; Esc and overlay-click also close.
@components.Dialog(components.DialogProps{
	Title:       "New project",
	Description: "Give the project a name. Validation happens server-side, inside the modal, via OOB.",
}) {
	<form hx-post="/demos/dialog/submit" hx-swap="none">
		@components.Stack(components.StackProps{Gap: 4}) {
			@DialogNameField("", "", false)
			<div class="dialog__footer">
				@components.DialogClose() {
					Cancel
				}
				@components.Button(components.ButtonProps{Type: "submit"}) {
					Create
				}
			</div>
		}
	</form>
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "side-panel",
	Description: "Sheet/drawer sliding from either edge, loaded into the global #panel-root slot. Same open/close model as Dialog; the swap delay lets the slide-out transition play.",
	Examples: []Example{
		{
			ID:    "side-panel/trigger",
			Title: "Opening a panel",
			Note:  "Live — the buttons load the demo panel into #panel-root from either side.",
			Src: `// SidePanelProps.Side: "right" (default) | "left" — here passed as a
// query param that the demo endpoint forwards into the props.
@components.Stack(components.StackProps{Row: true, Gap: 3}) {
	@components.Button(components.ButtonProps{Variant: components.ButtonOutline, Attrs: templ.Attributes{
		"hx-get": "/demos/panel/example?side=right", "hx-target": "#panel-root", "hx-swap": "innerHTML",
	}}) {
		Open right
	}
	@components.Button(components.ButtonProps{Variant: components.ButtonOutline, Attrs: templ.Attributes{
		"hx-get": "/demos/panel/example?side=left", "hx-target": "#panel-root", "hx-swap": "innerHTML",
	}}) {
		Open left
	}
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "image-viewer",
	Description: "Thumbnail grid opening a full-screen lightbox in #modal-root. Prev/next (buttons or arrow keys) are hx-gets — the current index is server state.",
	Examples: []Example{
		{
			ID:    "image-viewer/thumbs",
			Title: "Gallery",
			Note:  "Live — click a thumbnail. URL is the lightbox endpoint; ?img=<index> is appended per image.",
			Src: `// ViewerImage: Src, Thumb (falls back to Src), Caption.
// Also available: Class, Attrs
@components.ImageThumbs(components.ImageThumbsProps{
	URL: "/demos/viewer",
	Images: []components.ViewerImage{
		{Src: "/static/images/img-1.svg", Caption: "Dunes at dusk"},
		{Src: "/static/images/img-2.svg", Caption: "Forest canopy"},
		{Src: "/static/images/img-3.svg", Caption: "Sunset ridge"},
		{Src: "/static/images/img-4.svg", Caption: "Nebula field"},
	},
})`,
		},
	},
})
