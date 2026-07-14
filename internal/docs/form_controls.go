package docs

var _ = register(ComponentDoc{
	Slug:        "input",
	Description: "Single-line text input.",
	Examples: []Example{
		{
			ID:    "input/basic",
			Title: "Basic",
			Src: `// Type defaults to "text" — any HTML input type works.
// Also available: ID, Name, Value, Disabled (bool), Class, Attrs
@components.Stack(components.StackProps{Gap: 4, Class: "demo-fill"}) {
	@components.Input(components.InputProps{Placeholder: "Email address", Type: "email"})
	@components.Input(components.InputProps{Value: "prefilled", Name: "handle"})
}`,
		},
		{
			ID:    "input/states",
			Title: "Invalid and disabled",
			Note:  "Invalid sets aria-invalid, which drives the destructive styling.",
			Src: `@components.Stack(components.StackProps{Gap: 4, Class: "demo-fill"}) {
	// Invalid: true marks the control for error styling
	@components.Input(components.InputProps{Value: "not-an-email", Invalid: true})
	@components.Input(components.InputProps{Placeholder: "Disabled", Disabled: true})
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "textarea",
	Description: "Multi-line text input.",
	Examples: []Example{
		{
			ID:    "textarea/basic",
			Title: "Basic",
			Src: `// Rows defaults to 3.
// Also available: ID, Name, Value, Invalid (bool), Disabled (bool), Class, Attrs
@components.Stack(components.StackProps{Gap: 4, Class: "demo-fill"}) {
	@components.Textarea(components.TextareaProps{Placeholder: "Tell us about your project", Rows: 4})
	@components.Textarea(components.TextareaProps{Value: "Too short", Invalid: true})
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "select",
	Description: "Native select element, styled to match the other controls. The selected option is server state: pass Value.",
	Examples: []Example{
		{
			ID:    "select/basic",
			Title: "With a placeholder",
			Src: `// Placeholder renders a disabled first option, selected while Value is "".
// Also available: ID, Invalid (bool), Disabled (bool), Class, Attrs
@components.Select(components.SelectProps{
	Name:        "fruit",
	Placeholder: "Pick a fruit",
	Options: []components.SelectOption{
		{Value: "apple", Label: "Apple"},
		{Value: "banana", Label: "Banana"},
		{Value: "durian", Label: "Durian", Disabled: true}, // per-option disable
	},
})`,
		},
		{
			ID:    "select/value",
			Title: "With a value",
			Src: `// Value marks the selected option server-side — no client state.
@components.Select(components.SelectProps{
	Name:  "fruit",
	Value: "cherry",
	Options: []components.SelectOption{
		{Value: "apple", Label: "Apple"},
		{Value: "cherry", Label: "Cherry"},
	},
})`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "checkbox",
	Description: "Pure-CSS styled native checkbox with a springy check animation.",
	Examples: []Example{
		{
			ID:    "checkbox/basic",
			Title: "States",
			Note:  "Wrap in a Label for a clickable row; disabled rows dim as a whole.",
			Src: `// Also available: ID, Value (defaults to "on"), Class, Attrs
@components.Stack(components.StackProps{Gap: 3}) {
	@components.Label(components.LabelProps{}) {
		@components.Checkbox(components.CheckboxProps{Name: "terms"})
		Accept terms and conditions
	}
	@components.Label(components.LabelProps{}) {
		@components.Checkbox(components.CheckboxProps{Name: "news", Checked: true})
		Subscribe to the newsletter
	}
	@components.Label(components.LabelProps{}) {
		@components.Checkbox(components.CheckboxProps{Name: "off", Disabled: true})
		Disabled
	}
	@components.Label(components.LabelProps{}) {
		@components.Checkbox(components.CheckboxProps{Name: "locked", Checked: true, Disabled: true})
		Disabled and checked
	}
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "radio-group",
	Description: "Group of native radios; the checked item comes from the server via Value.",
	Examples: []Example{
		{
			ID:    "radio-group/basic",
			Title: "With descriptions",
			Src: `// Value selects the checked item (matches RadioItem.Value).
// RadioItem also has: Disabled (bool)
@components.RadioGroup(components.RadioGroupProps{
	Name:  "plan",
	Value: "pro",
	Items: []components.RadioItem{
		{Value: "free", Label: "Free", Description: "For side projects and evaluation."},
		{Value: "pro", Label: "Pro", Description: "For small teams that ship."},
		{Value: "enterprise", Label: "Enterprise", Description: "Custom contracts and SSO.", Disabled: true},
	},
})`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "switch",
	Description: "A checkbox with role=switch, styled as a toggle. Disabled switches render as a hollow outlined track so they can never be mistaken for enabled-off.",
	Examples: []Example{
		{
			ID:    "switch/basic",
			Title: "States",
			Src: `// Also available: ID, Class, Attrs
@components.Stack(components.StackProps{Gap: 3}) {
	@components.Label(components.LabelProps{}) {
		@components.Switch(components.SwitchProps{Name: "notifications", Checked: true})
		Email notifications
	}
	@components.Label(components.LabelProps{}) {
		@components.Switch(components.SwitchProps{Name: "marketing"})
		Marketing emails
	}
	@components.Label(components.LabelProps{}) {
		@components.Switch(components.SwitchProps{Name: "locked", Disabled: true})
		Disabled
	}
	@components.Label(components.LabelProps{}) {
		@components.Switch(components.SwitchProps{Name: "locked-on", Checked: true, Disabled: true})
		Disabled and on
	}
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "field",
	Description: "The form-row wrapper: label, control, help or error text. Give it a stable ID and it becomes the unit of out-of-band re-rendering — see the Form page.",
	Examples: []Example{
		{
			ID:    "field/basic",
			Title: "Help and error text",
			Note:  "Error wins over Help when both are set; pair it with Invalid on the control.",
			Src: `// Also available: OOB (bool — adds hx-swap-oob for handler re-renders),
//                 Class, Attrs
@components.Stack(components.StackProps{Gap: 6, Class: "demo-fill"}) {
	@components.Field(components.FieldProps{
		ID:    "f-name",
		Label: "Display name",
		For:   "f-name-input", // points the label at the control
		Help:  "Shown on your public profile.",
	}) {
		@components.Input(components.InputProps{ID: "f-name-input", Name: "display_name", Placeholder: "ada"})
	}
	@components.Field(components.FieldProps{
		ID:    "f-email",
		Label: "Email",
		For:   "f-email-input",
		Error: "That address is already in use.",
	}) {
		@components.Input(components.InputProps{ID: "f-email-input", Name: "email", Value: "ada@example.com", Invalid: true})
	}
}`,
		},
	},
})

var _ = register(ComponentDoc{
	Slug:        "label",
	Description: "Form label. Wrap a control to get a clickable row; labels of disabled controls dim automatically.",
	Examples: []Example{
		{
			ID:    "label/basic",
			Title: "Wrapping a control",
			Src: `// For points at a control id when not wrapping. Also: Class, Attrs
@components.Label(components.LabelProps{}) {
	@components.Checkbox(components.CheckboxProps{Name: "ok"})
	Clicking this text toggles the box
}`,
		},
	},
})
