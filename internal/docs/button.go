package docs

var _ = register(ComponentDoc{
	Slug:        "button",
	Description: "Clickable button in six variants and four sizes. Every example below is live: switch to Code, edit the snippet, and Run it.",
	Examples: []Example{
		{
			ID:    "button/variants",
			Title: "Variants",
			Note:  "Variant selects the visual weight; the zero value is the filled primary button.",
			Src: `// Variant: ButtonDefault | ButtonSecondary | ButtonDestructive |
//          ButtonOutline | ButtonGhost | ButtonLink
// Also available: Size, Type ("button"|"submit"), Disabled (bool),
//                 Class (string), Attrs (templ.Attributes)
@components.Stack(components.StackProps{Row: true, Wrap: true, Gap: 3}) {
	@components.Button(components.ButtonProps{}) {
		Default
	}
	@components.Button(components.ButtonProps{Variant: components.ButtonSecondary}) {
		Secondary
	}
	@components.Button(components.ButtonProps{Variant: components.ButtonDestructive}) {
		Destructive
	}
	@components.Button(components.ButtonProps{Variant: components.ButtonOutline}) {
		Outline
	}
	@components.Button(components.ButtonProps{Variant: components.ButtonGhost}) {
		Ghost
	}
	@components.Button(components.ButtonProps{Variant: components.ButtonLink}) {
		Link
	}
}`,
		},
		{
			ID:    "button/sizes",
			Title: "Sizes",
			Note:  "SizeIcon makes a square button for a single icon — give it an aria-label.",
			Src: `// Size: SizeDefault | SizeSm | SizeLg | SizeIcon
@components.Stack(components.StackProps{Row: true, Wrap: true, Gap: 3, Align: "center"}) {
	@components.Button(components.ButtonProps{Size: components.SizeSm, Variant: components.ButtonOutline}) {
		Small
	}
	@components.Button(components.ButtonProps{Variant: components.ButtonOutline}) {
		Default
	}
	@components.Button(components.ButtonProps{Size: components.SizeLg, Variant: components.ButtonOutline}) {
		Large
	}
	@components.Button(components.ButtonProps{
		Size:  components.SizeIcon,
		Variant: components.ButtonOutline,
		Attrs: templ.Attributes{"aria-label": "Settings"}, // icon-only: label it
	}) {
		@components.IconSettings()
	}
}`,
		},
		{
			ID:    "button/htmx",
			Title: "With htmx behavior",
			Note:  "Attrs attaches any hx-* attribute — this button fires a real server-rendered toast (try it in the preview).",
			Src: `// Attrs takes any attribute: hx-*, aria-*, data-*, id, title…
@components.Button(components.ButtonProps{
	Variant: components.ButtonOutline,
	Attrs: templ.Attributes{
		"hx-post": "/demos/toast/trigger",
		"hx-vals": "{\"variant\":\"success\"}",
		"hx-swap": "none", // the toast arrives out-of-band
	},
}) {
	Fire a toast
}`,
		},
		{
			ID:    "button/disabled",
			Title: "Disabled",
			Src: `// Disabled buttons drop pointer events and dim to 50%.
@components.Stack(components.StackProps{Row: true, Gap: 3}) {
	@components.Button(components.ButtonProps{Disabled: true}) {
		Disabled
	}
	@components.Button(components.ButtonProps{Variant: components.ButtonOutline, Disabled: true}) {
		Disabled outline
	}
}`,
		},
	},
})
