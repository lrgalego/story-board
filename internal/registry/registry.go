// Package registry is the single source of truth for the component
// catalog: it drives the storybook sidebar, routing, and demo dispatch.
package registry

type Component struct {
	Slug  string
	Name  string
	Group string
}

// Components is ordered; groups render in first-seen order.
var Components = []Component{
	// Form
	{Slug: "button", Name: "Button", Group: "Form"},
	{Slug: "input", Name: "Input", Group: "Form"},
	{Slug: "textarea", Name: "Textarea", Group: "Form"},
	{Slug: "select", Name: "Select", Group: "Form"},
	{Slug: "checkbox", Name: "Checkbox", Group: "Form"},
	{Slug: "radio-group", Name: "Radio Group", Group: "Form"},
	{Slug: "switch", Name: "Switch", Group: "Form"},
	{Slug: "label", Name: "Label", Group: "Form"},
	{Slug: "field", Name: "Field", Group: "Form"},
	{Slug: "form", Name: "Form (OOB validation)", Group: "Form"},
	{Slug: "content-editable", Name: "Editor", Group: "Form"},

	// Layout
	{Slug: "layout", Name: "Container / Grid / Stack", Group: "Layout"},
	{Slug: "board", Name: "Board", Group: "Layout"},
	{Slug: "card", Name: "Card", Group: "Layout"},
	{Slug: "separator", Name: "Separator", Group: "Layout"},

	// Display
	{Slug: "badge", Name: "Badge", Group: "Display"},
	{Slug: "alert", Name: "Alert", Group: "Display"},
	{Slug: "table", Name: "Table", Group: "Display"},
	{Slug: "avatar", Name: "Avatar", Group: "Display"},
	{Slug: "skeleton", Name: "Skeleton", Group: "Display"},
	{Slug: "progress", Name: "Progress", Group: "Display"},
	{Slug: "breadcrumb", Name: "Breadcrumb", Group: "Display"},
	{Slug: "icons", Name: "Icons", Group: "Display"},
	{Slug: "image-viewer", Name: "Image Viewer", Group: "Display"},

	// Overlay
	{Slug: "dialog", Name: "Dialog / Modal", Group: "Overlay"},
	{Slug: "side-panel", Name: "Side Panel", Group: "Overlay"},
	{Slug: "dropdown", Name: "Dropdown Menu", Group: "Overlay"},
	{Slug: "toast", Name: "Toast", Group: "Overlay"},

	// Navigation
	{Slug: "sidebar", Name: "Sidebar", Group: "Navigation"},
	{Slug: "playground", Name: "Playground", Group: "Navigation"},
	{Slug: "tabs", Name: "Tabs", Group: "Navigation"},
	{Slug: "tab-panel", Name: "Tab Panel (responsive)", Group: "Navigation"},
	{Slug: "accordion", Name: "Accordion", Group: "Navigation"},
	{Slug: "pagination", Name: "Pagination", Group: "Navigation"},
}

// Groups returns group names in first-seen order.
func Groups() []string {
	seen := map[string]bool{}
	var out []string
	for _, c := range Components {
		if !seen[c.Group] {
			seen[c.Group] = true
			out = append(out, c.Group)
		}
	}
	return out
}

// ByGroup returns the components belonging to a group, in catalog order.
func ByGroup(group string) []Component {
	var out []Component
	for _, c := range Components {
		if c.Group == group {
			out = append(out, c)
		}
	}
	return out
}

// Lookup finds a component by slug.
func Lookup(slug string) (Component, bool) {
	for _, c := range Components {
		if c.Slug == slug {
			return c, true
		}
	}
	return Component{}, false
}
