package docs

var _ = register(ComponentDoc{
	Slug:        "badge",
	Description: "Small status label.",
	Examples: []Example{
		{
			ID:    "badge/variants",
			Title: "Variants",
			Src: `// Badge takes positional args: (variant, attrs).
// Variant: BadgeDefault | BadgeSecondary | BadgeDestructive |
//          BadgeSuccess | BadgeOutline
@components.Stack(components.StackProps{Row: true, Wrap: true, Gap: 3}) {
	@components.Badge(components.BadgeDefault, nil) {
		Default
	}
	@components.Badge(components.BadgeSecondary, nil) {
		Secondary
	}
	@components.Badge(components.BadgeDestructive, nil) {
		Destructive
	}
	@components.Badge(components.BadgeSuccess, nil) {
		Success
	}
	@components.Badge(components.BadgeOutline, nil) {
		Outline
	}
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "alert",
	Description: "Callout for statuses and important notes, with a variant icon.",
	Examples: []Example{
		{
			ID:    "alert/variants",
			Title: "Variants",
			Src: `// Variant: AlertDefault | AlertDestructive | AlertSuccess
// The icon is chosen by variant automatically.
// Also available: Class, Attrs
@components.Stack(components.StackProps{Gap: 4, Class: "demo-fill"}) {
	@components.Alert(components.AlertProps{Title: "Heads up!"}) {
		You can change the workspace region in settings.
	}
	@components.Alert(components.AlertProps{Variant: components.AlertDestructive, Title: "Payment failed"}) {
		Your card was declined. Update the billing details.
	}
	@components.Alert(components.AlertProps{Variant: components.AlertSuccess, Title: "Backup complete"}) {
		The nightly export finished without warnings.
	}
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "avatar",
	Description: "Image avatar with an initials fallback when no image is set.",
	Examples: []Example{
		{
			ID:    "avatar/basic",
			Title: "Sizes and fallback",
			Src: `// Size: "sm" | "" (default) | "lg"
// Src empty -> Fallback initials render instead. Also: Class, Attrs
@components.Stack(components.StackProps{Row: true, Gap: 4, Align: "center"}) {
	@components.Avatar(components.AvatarProps{Src: "/static/images/img-4.svg", Alt: "Nebula", Size: "sm"})
	@components.Avatar(components.AvatarProps{Src: "/static/images/img-1.svg", Alt: "Dunes"})
	@components.Avatar(components.AvatarProps{Src: "/static/images/img-5.svg", Alt: "Lagoon", Size: "lg"})
	@components.Avatar(components.AvatarProps{Fallback: "AL", Alt: "Ada Lovelace"})
	@components.Avatar(components.AvatarProps{Fallback: "GH", Alt: "Grace Hopper", Size: "lg"})
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "skeleton",
	Description: "Loading placeholder with a shimmer sweep.",
	Examples: []Example{
		{
			ID:    "skeleton/basic",
			Title: "Card placeholder",
			Note:  "Skeleton takes one positional arg: extra classes that give it shape.",
			Src: `// Size/shape comes from the class you pass — any width/height/radius
// utility or custom class works.
@components.Stack(components.StackProps{Row: true, Gap: 4, Align: "center"}) {
	@components.Skeleton("skeleton--avatar")
	@components.Stack(components.StackProps{Gap: 2}) {
		@components.Skeleton("skeleton--line-lg")
		@components.Skeleton("skeleton--line-sm")
	}
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "progress",
	Description: "Determinate progress bar; width is computed server-side.",
	Examples: []Example{
		{
			ID:    "progress/basic",
			Title: "Values",
			Src: `// Max defaults to 100. Also available: Class, Attrs
@components.Stack(components.StackProps{Gap: 4, Class: "demo-fill"}) {
	@components.Progress(components.ProgressProps{Value: 25})
	@components.Progress(components.ProgressProps{Value: 60})
	@components.Progress(components.ProgressProps{Value: 3, Max: 4}) // custom scale
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "breadcrumb",
	Description: "Path navigation; a crumb without Href is the current page.",
	Examples: []Example{
		{
			ID:    "breadcrumb/basic",
			Title: "Basic",
			Src: `// Breadcrumb takes positional args: (crumbs, attrs).
// Empty Href renders the crumb as the current page (aria-current).
@components.Breadcrumb([]components.Crumb{
	{Label: "Home", Href: "/"},
	{Label: "Components", Href: "/components/breadcrumb"},
	{Label: "Breadcrumb"},
}, nil)`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "separator",
	Description: "Horizontal or vertical dividing line.",
	Examples: []Example{
		{
			ID:    "separator/basic",
			Title: "Both orientations",
			Src: `// Separator takes positional args: (orientation, attrs).
// orientation: "" (horizontal, default) | "vertical"
@components.Stack(components.StackProps{Gap: 3, Class: "demo-fill"}) {
	<p>An open-source component library.</p>
	@components.Separator("", nil)
	@components.Stack(components.StackProps{Row: true, Gap: 3, Align: "center"}) {
		<span>Docs</span>
		@components.Separator("vertical", nil)
		<span>Source</span>
		@components.Separator("vertical", nil)
		<span>Blog</span>
	}
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "icons",
	Description: "The built-in inline-SVG icon set. Icons are 1em squares that inherit currentColor, so they scale with font-size and adapt to both themes.",
	Examples: []Example{
		{
			ID:    "icons/set",
			Title: "The set",
			Src: `// All icons take no arguments. Size via font-size, color via color.
@components.Stack(components.StackProps{Row: true, Wrap: true, Gap: 4, Class: "demo-icons"}) {
	@components.IconSun()
	@components.IconMoon()
	@components.IconX()
	@components.IconCheck()
	@components.IconChevronDown()
	@components.IconChevronLeft()
	@components.IconChevronRight()
	@components.IconChevronsUpDown()
	@components.IconArrowUp()
	@components.IconArrowDown()
	@components.IconSearch()
	@components.IconInfo()
	@components.IconAlertTriangle()
	@components.IconCheckCircle()
	@components.IconBold()
	@components.IconItalic()
	@components.IconUnderline()
	@components.IconStrikethrough()
	@components.IconList()
	@components.IconListOrdered()
	@components.IconEraser()
	@components.IconMenu()
	@components.IconSettings()
}`,
		},
		{
			ID:    "icons/in-context",
			Title: "In context",
			Src: `// Icons inherit size and color from their parent.
@components.Stack(components.StackProps{Row: true, Gap: 3, Align: "center"}) {
	@components.Button(components.ButtonProps{}) {
		@components.IconCheck()
		Save
	}
	@components.Badge(components.BadgeSuccess, nil) {
		@components.IconCheckCircle()
		Deployed
	}
}`,
		},
	},
})
