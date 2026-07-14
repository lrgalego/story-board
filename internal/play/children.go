package play

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"reflect"

	"github.com/a-h/templ"

	"story-board/internal/sanitize"
)

// withChildren renders c with children installed in its context — the
// Go-side equivalent of `@c { children }` in a .templ file.
func withChildren(c templ.Component, children templ.Component) templ.Component {
	if children == nil {
		return c
	}
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(templ.WithChildren(ctx, children), w)
	})
}

// buildNodes turns a scanned node list into one templ.Component.
func (e *evaluator) buildNodes(nodes []node) (templ.Component, *Error) {
	if len(nodes) == 0 {
		return nil, nil
	}
	parts := make([]templ.Component, 0, len(nodes))
	for _, n := range nodes {
		switch v := n.(type) {
		case textNode:
			// Inert markup profile: whitelisted tags, class-only
			// attributes, everything else escaped or unwrapped.
			parts = append(parts, templ.Raw(sanitize.Playground(v.text)))
		case blockNode:
			c, err := e.buildBlock(v)
			if err != nil {
				return nil, err
			}
			parts = append(parts, c)
		}
	}
	if len(parts) == 1 {
		return parts[0], nil
	}
	return templ.Join(parts...), nil
}

// buildBlock resolves one @components.X(...) block into a component.
func (e *evaluator) buildBlock(b blockNode) (templ.Component, *Error) {
	entry, ok := Registry[b.name]
	if !ok {
		return nil, errAt(e.src, b.off, "unknown component @components.%s%s", b.name, componentSuggestion(b.name))
	}
	args, fset, err := e.parseArgs(b)
	if err != nil {
		return nil, err
	}

	var built []any
	switch entry.Kind {
	case KindNoArgs:
		if len(args) != 0 {
			return nil, errAt(e.src, b.argsOff, "@components.%s takes no arguments", b.name)
		}
	case KindProps:
		if len(args) != 1 {
			return nil, errAt(e.src, b.argsOff, "@components.%s takes exactly one %s{...} argument", b.name, entry.PropsType.Name())
		}
		v, verr := e.value(b, fset, args[0], entry.PropsType)
		if verr != nil {
			return nil, verr
		}
		built = []any{v.Interface()}
	case KindPositional:
		if len(args) != len(entry.ArgTypes) {
			return nil, errAt(e.src, b.argsOff, "@components.%s takes %d argument(s)", b.name, len(entry.ArgTypes))
		}
		for i, a := range args {
			v, verr := e.value(b, fset, a, entry.ArgTypes[i])
			if verr != nil {
				return nil, verr
			}
			built = append(built, v.Interface())
		}
	}

	// Post-build policy: URL-ish and ID-ish string fields anywhere in
	// the built values must stay same-origin / ident-safe.
	for _, arg := range built {
		if msg := validateValue(reflect.ValueOf(arg)); msg != "" {
			return nil, errAt(e.src, b.argsOff, "@components.%s: %s", b.name, msg)
		}
	}
	if entry.Check != nil {
		if msg := entry.Check(built); msg != "" {
			return nil, errAt(e.src, b.argsOff, "@components.%s: %s", b.name, msg)
		}
	}

	children, cerr := e.buildNodes(b.children)
	if cerr != nil {
		return nil, cerr
	}
	return entry.Render(built, children), nil
}

// Eval parses and builds a snippet without rendering it.
func Eval(src string) (templ.Component, *Error) {
	nodes, err := scan(src)
	if err != nil {
		return nil, err
	}
	e := &evaluator{src: src}
	c, err := e.buildNodes(nodes)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, &Error{Msg: "the snippet is empty — add a @components.… call"}
	}
	return c, nil
}

// Render evaluates a snippet and renders it to HTML. Panics anywhere in
// evaluation or rendering become friendly errors, never a 500.
func Render(ctx context.Context, src string) (html string, rerr *Error) {
	defer func() {
		if r := recover(); r != nil {
			rerr = &Error{Msg: fmt.Sprintf("the snippet could not be rendered: %v", r)}
		}
	}()
	c, err := Eval(src)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if renderErr := c.Render(ctx, &buf); renderErr != nil {
		return "", &Error{Msg: fmt.Sprintf("the snippet could not be rendered: %v", renderErr)}
	}
	return buf.String(), nil
}
