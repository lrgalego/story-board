// Package docs is the pure-data registry of documentation examples.
// Each example's Src is a playground snippet (see internal/play for the
// grammar). Snippet comment conventions:
//
//  1. Enum fields list every option, pipe-separated:
//     // Variant: ButtonDefault | ButtonSecondary | ButtonDestructive | …
//  2. Fields the example doesn't use get one line:
//     // Also available: Size, Type, Disabled (bool), Class, Attrs
//  3. Inline nudges go after the field:
//     Size: components.SizeIcon, // needs aria-label in Attrs
//
// Snippets are backquoted Go literals; the playground grammar only
// permits interpreted "…" strings, so a snippet can never contain a
// backtick.
package docs

import "fmt"

type Example struct {
	ID       string // "button/variants" — path for POST /play/{slug}/{example}
	Title    string
	Note     string // optional description under the title
	Src      string // default snippet
	ReadOnly bool   // curated: code shown as <pre>, preview server-supplied
}

type ComponentDoc struct {
	Slug        string // must exist in the component registry
	Description string // page-level intro
	Examples    []Example
}

var (
	ordered []ComponentDoc
	bySlug  = map[string]ComponentDoc{}
	byID    = map[string]Example{}
)

// register wires a ComponentDoc in at package init; example IDs must be
// "<slug>/<name>" and unique.
func register(d ComponentDoc) struct{} {
	if _, dup := bySlug[d.Slug]; dup {
		panic(fmt.Sprintf("docs: duplicate component doc %q", d.Slug))
	}
	for _, ex := range d.Examples {
		if _, dup := byID[ex.ID]; dup {
			panic(fmt.Sprintf("docs: duplicate example id %q", ex.ID))
		}
		byID[ex.ID] = ex
	}
	ordered = append(ordered, d)
	bySlug[d.Slug] = d
	return struct{}{}
}

// ForComponent returns the doc for a component page.
func ForComponent(slug string) (ComponentDoc, bool) {
	d, ok := bySlug[slug]
	return d, ok
}

// Lookup finds one example by its full id ("button/variants").
func Lookup(id string) (Example, bool) {
	ex, ok := byID[id]
	return ex, ok
}

// All returns every registered doc (for tests).
func All() []ComponentDoc {
	return ordered
}
