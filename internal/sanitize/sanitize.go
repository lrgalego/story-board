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

// HTML sanitizes a fragment of user HTML.
func HTML(in string) string {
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
		writeNode(&b, n)
	}
	return b.String()
}

func writeNode(b *strings.Builder, n *html.Node) {
	switch n.Type {
	case html.TextNode:
		b.WriteString(html.EscapeString(n.Data))
	case html.ElementNode:
		name := strings.ToLower(n.Data)
		if dropped[name] {
			return
		}
		if allowed[name] {
			b.WriteString("<" + name + ">")
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				writeNode(b, c)
			}
			if name != "br" {
				b.WriteString("</" + name + ">")
			}
			return
		}
		// Unknown tag: unwrap, keep children.
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			writeNode(b, c)
		}
	default:
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			writeNode(b, c)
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
