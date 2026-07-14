package docs

var _ = register(ComponentDoc{
	Slug:        "playground",
	Description: "The component powering these docs. Every example is a Preview/Code tab pair whose snippet the server parses, whitelist-evaluates and renders — no client JS, no code execution. The snippet source rides each round trip as form state, so edits survive tab switches.",
	Examples: []Example{
		{
			ID:       "playground/registering",
			Title:    "Registering an example",
			Note:     "Examples are pure data in internal/docs — the preview below is a real, working playground rendered from the button page's first example (yes, a playground inside a playground).",
			ReadOnly: true,
			Src: `// internal/docs/<component>.go
var _ = register(ComponentDoc{
	Slug:        "button",
	Description: "Clickable button in six variants and four sizes.",
	Examples: []Example{
		{
			ID:    "button/variants",   // POST /play/button/variants
			Title: "Variants",
			Src: "…a commented snippet in the playground grammar…",
			// ReadOnly: true for examples that can't be evaluated
			// (forms, handler state, templ.Component fields).
		},
	},
})

// The snippet grammar: @components.Name(args) { children } blocks with
// Go literal arguments — strings, ints, bools, components.* constants,
// nested []components.X{{…}} slices and templ.Attributes{…} maps.
// Evaluation is whitelist-only: no calls, no idents, no event handlers,
// same-origin URLs, capped size and depth.`,
		},
	},
})
