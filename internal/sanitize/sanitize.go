// Package sanitize reduces user-submitted rich text to a strict
// whitelist of formatting tags with no attributes at all.
package sanitize

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// allowed tags keep their tag (attribute-free); everything else is
// unwrapped (children kept) except drop-listed subtrees.
var allowed = map[string]bool{
	"b": true, "strong": true,
	"i": true, "em": true,
	"u": true,
	"s": true, "strike": true, "del": true,
	"p": true, "div": true, "br": true,
	"ul": true, "ol": true, "li": true,
	"blockquote": true,
}

// dropped subtrees are removed entirely.
var dropped = map[string]bool{
	"script": true, "style": true, "iframe": true, "object": true,
	"embed": true, "link": true, "meta": true, "svg": true, "math": true,
}

// playgroundAllowed is the inert-markup profile used for raw HTML in
// documentation playground snippets: structural/inline tags only, and
// the class attribute survives (values escaped) so demo helper classes
// like "demo-cell" work. No form elements, no media, no attributes that
// could carry behavior.
var playgroundAllowed = map[string]bool{
	"p": true, "div": true, "span": true, "code": true, "pre": true,
	"strong": true, "em": true, "b": true, "i": true, "u": true, "s": true,
	"ul": true, "ol": true, "li": true, "br": true, "blockquote": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "small": true, "kbd": true,
}

// HTML sanitizes a fragment of user HTML (editor profile: formatting
// tags, no attributes at all).
func HTML(in string) string {
	return sanitizeWith(in, allowed, false)
}

// Playground sanitizes raw markup typed into docs playground snippets:
// inert tags only, class as the single allowed attribute.
func Playground(in string) string {
	return sanitizeWith(in, playgroundAllowed, true)
}

func sanitizeWith(in string, allow map[string]bool, keepClass bool) string {
	nodes, err := html.ParseFragment(strings.NewReader(in), &html.Node{
		Type:     html.ElementNode,
		Data:     "div",
		DataAtom: atom.Div,
	})
	if err != nil {
		return html.EscapeString(Text(in))
	}
	var b strings.Builder
	for _, n := range nodes {
		writeNode(&b, n, allow, keepClass)
	}
	return b.String()
}

func writeNode(b *strings.Builder, n *html.Node, allow map[string]bool, keepClass bool) {
	switch n.Type {
	case html.TextNode:
		b.WriteString(html.EscapeString(n.Data))
	case html.ElementNode:
		name := strings.ToLower(n.Data)
		if dropped[name] {
			return
		}
		if allow[name] {
			b.WriteString("<" + name)
			if keepClass {
				for _, a := range n.Attr {
					if strings.ToLower(a.Key) == "class" {
						b.WriteString(` class="` + html.EscapeString(a.Val) + `"`)
						break
					}
				}
			}
			b.WriteString(">")
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				writeNode(b, c, allow, keepClass)
			}
			if name != "br" {
				b.WriteString("</" + name + ">")
			}
			return
		}
		// Unknown tag: unwrap, keep children.
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			writeNode(b, c, allow, keepClass)
		}
	default:
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			writeNode(b, c, allow, keepClass)
		}
	}
}

// Text extracts the plain text of an HTML fragment (for counts).
func Text(in string) string {
	nodes, err := html.ParseFragment(strings.NewReader(in), &html.Node{
		Type:     html.ElementNode,
		Data:     "div",
		DataAtom: atom.Div,
	})
	if err != nil {
		return in
	}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		if n.Type == html.ElementNode {
			name := strings.ToLower(n.Data)
			if dropped[name] {
				return
			}
			if name == "br" || name == "p" || name == "div" || name == "li" {
				defer b.WriteString(" ")
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return strings.TrimSpace(b.String())
}
