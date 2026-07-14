package docs

var _ = register(ComponentDoc{
	Slug:        "tabs",
	Description: "Server-state tabs: the active tab is a query param and every trigger is an hx-get; the server re-renders the whole component.",
	Examples: []Example{
		{
			ID:    "tabs/basic",
			Title: "Basic",
			Note:  "This preview is live — clicking a trigger swaps in the server's canonical render for that tab (your edited children will be replaced by the endpoint's).",
			Src: `// URL is the endpoint that re-renders this component; the clicked
// trigger appends ?tab=<Value>. PushURL makes states deep-linkable.
// Children = the active panel's content (the server decides).
// Also available: Class, Attrs
@components.Tabs(components.TabsProps{
	ID:      "demo-tabs",
	Active:  "account",
	Tabs: []components.Tab{
		{Value: "account", Label: "Account"},
		{Value: "password", Label: "Password"},
		{Value: "team", Label: "Team"},
	},
	URL:     "/demos/tabs",
	PushURL: false,
}) {
	<p>Update your account details. The active tab is chosen by the server.</p>
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "tab-panel",
	Description: "Same server-state model as Tabs, responsive presentation: a top strip on desktop becomes a floating bottom menu below 768px, pinned to the visual viewport (address-bar safe).",
	Examples: []Example{
		{
			ID:    "tab-panel/basic",
			Title: "Responsive",
			Note:  "Resize the window below 768px to see the floating bottom menu. Interaction swaps in the server's render.",
			Src: `// API matches Tabs. On mobile the trigger strip is position:fixed with
// bottom: max(0.75rem, env(safe-area-inset-bottom)).
@components.TabPanel(components.TabPanelProps{
	ID:     "demo-tabpanel",
	Active: "overview",
	Tabs: []components.Tab{
		{Value: "overview", Label: "Overview"},
		{Value: "activity", Label: "Activity"},
		{Value: "reports", Label: "Reports"},
		{Value: "settings", Label: "Settings"},
	},
	URL: "/demos/tab-panel",
}) {
	<p>At desktop widths the triggers sit on top like regular tabs.</p>
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "pagination",
	Description: "Windowed page links; every link is an hx-get carrying ?page=n. See the Table page for pagination wired to live data.",
	Examples: []Example{
		{
			ID:    "pagination/basic",
			Title: "Windowing",
			Src: `// TotalPages > 7 windows around the current page with ellipses.
// Extra preserves other query params, Target is the htmx swap target.
// Also available: PushURL (bool), Class, Attrs
@components.Stack(components.StackProps{Gap: 4}) {
	@components.Pagination(components.PaginationProps{Page: 1, TotalPages: 5, URL: "/demos/table", Target: "#table-demo"})
	@components.Pagination(components.PaginationProps{Page: 6, TotalPages: 12, URL: "/demos/table", Target: "#table-demo"})
	@components.Pagination(components.PaginationProps{Page: 12, TotalPages: 12, URL: "/demos/table", Target: "#table-demo"})
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "sidebar",
	Description: "Grouped, filterable navigation. The scroll container and filter input live outside the list swap unit, so re-renders never lose scroll or focus. This storybook's own sidebar is this component.",
	Examples: []Example{
		{
			ID:    "sidebar/basic",
			Title: "Filterable groups",
			Note:  "Type in the filter — the list re-renders server-side on every keystroke (debounced). FilterURL here points at a live demo endpoint, so filtering replaces this preview's data with the server's.",
			Src: `// Groups nest SidebarItem literals; Active highlights an item.
// FilterURL re-renders the list for ?q=.
// Also available: Target, PushURL, FilterVals, OOB, Attrs
@components.Sidebar(components.SidebarProps{
	ID:        "demo-sb",
	FilterURL: "/demos/sidebar",
	Class:     "sidebar-demo-frame", // storybook helper: bordered, scrollable
	Groups: []components.SidebarGroup{
		{Label: "Workspace", Items: []components.SidebarItem{
			{Label: "Dashboard", Href: "/components/sidebar", Active: true},
			{Label: "Projects", Href: "/components/sidebar"},
			{Label: "Reports", Href: "/components/sidebar"},
		}},
		{Label: "Administration", Items: []components.SidebarItem{
			{Label: "Members", Href: "/components/sidebar"},
			{Label: "Billing", Href: "/components/sidebar"},
			{Label: "Settings", Href: "/components/sidebar"},
		}},
	},
})`,
		},
	},
})
