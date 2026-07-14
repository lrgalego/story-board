package play

import (
	"context"
	"strings"
	"testing"

	"story-board/internal/docs"
)

// TestAllEditableExamplesRender is the drift tripwire: every editable
// docs snippet must parse, evaluate and render against the current
// component APIs, and must carry at least one explanatory comment.
func TestAllEditableExamplesRender(t *testing.T) {
	seen := 0
	for _, doc := range docs.All() {
		for _, ex := range doc.Examples {
			ex := ex
			t.Run(ex.ID, func(t *testing.T) {
				if ex.Title == "" {
					t.Error("example has no title")
				}
				if strings.TrimSpace(ex.Src) == "" {
					t.Fatal("example has no source")
				}
				if ex.ReadOnly {
					return
				}
				if !strings.Contains(ex.Src, "//") {
					t.Error("editable example has no explanatory comment")
				}
				html, err := Render(context.Background(), ex.Src)
				if err != nil {
					t.Fatalf("snippet does not evaluate: %v", err)
				}
				if strings.TrimSpace(html) == "" {
					t.Fatal("snippet rendered to empty output")
				}
			})
			seen++
		}
	}
	if seen == 0 {
		t.Fatal("no docs examples registered")
	}
}
