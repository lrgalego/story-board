package docs

var _ = register(ComponentDoc{
	Slug:        "layout",
	Description: "Layout primitives over plain CSS utility classes: Container, Grid and Stack.",
	Examples: []Example{
		{
			ID:    "layout/grid",
			Title: "Grid",
			Note:  "Column counts map to literal CSS classes (1–6 and 12; Md/Lg for breakpoints).",
			Src: `// Cols/ColsMd/ColsLg: 1-6 or 12 · Gap: 1,2,3,4,6,8
// Also available: Class, Attrs
@components.Grid(components.GridProps{Cols: 1, ColsMd: 3, Gap: 4, Class: "demo-fill"}) {
	<div class="demo-cell">One</div>
	<div class="demo-cell">Two</div>
	<div class="demo-cell">Three</div>
	<div class="demo-cell">Four</div>
	<div class="demo-cell">Five</div>
	<div class="demo-cell">Six</div>
}`,
		},
		{
			ID:    "layout/stack",
			Title: "Stack",
			Src: `// Vertical by default; Row for horizontal.
// Align/Justify: "start" | "center" | "end" | "stretch"/"between"
// Also available: Wrap (bool), Gap, Class, Attrs
@components.Stack(components.StackProps{Row: true, Gap: 3, Justify: "between", Class: "demo-fill"}) {
	<div class="demo-cell">Start</div>
	<div class="demo-cell">Middle</div>
	<div class="demo-cell">End</div>
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "card",
	Description: "Content container with header, content and footer slots.",
	Examples: []Example{
		{
			ID:    "card/composed",
			Title: "Composition",
			Note:  "Card takes positional args (class, attrs); the slot components take none.",
			Src: `// Slots: CardHeader > CardTitle + CardDescription, CardContent, CardFooter
@components.Card("demo-card", nil) {
	@components.CardHeader() {
		@components.CardTitle() {
			Create project
		}
		@components.CardDescription() {
			Deploy your new project in one click.
		}
	}
	@components.CardContent() {
		@components.Field(components.FieldProps{ID: "c-name", Label: "Name", For: "c-name-input"}) {
			@components.Input(components.InputProps{ID: "c-name-input", Name: "name", Placeholder: "my-project"})
		}
	}
	@components.CardFooter() {
		@components.Button(components.ButtonProps{Variant: components.ButtonOutline}) {
			Cancel
		}
		@components.Button(components.ButtonProps{}) {
			Deploy
		}
	}
}`,
		},
	},
})
