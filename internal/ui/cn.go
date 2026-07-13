// Package ui holds shared helpers for templ components.
package ui

import "strings"

// Cn joins class names, skipping empties. Unlike tailwind-merge there is no
// conflict resolution: component variants are designed not to overlap.
func Cn(classes ...string) string {
	out := make([]string, 0, len(classes))
	for _, c := range classes {
		if c != "" {
			out = append(out, c)
		}
	}
	return strings.Join(out, " ")
}
