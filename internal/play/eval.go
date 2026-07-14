package play

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

const maxSliceLen = 50

// argPrefix wraps a raw argument list into a parseable call expression.
// It must stay on one line and its length feeds position mapping.
const argPrefix = "F("

var templComponentType = reflect.TypeOf((*templ.Component)(nil)).Elem()

type evaluator struct {
	src string // whole snippet, for error positions
}

// snippetErr maps an offset inside a block's rawArgs back to the snippet.
func (e *evaluator) argErr(b blockNode, exprOffset int, format string, args ...any) *Error {
	off := b.argsOff + exprOffset - len(argPrefix)
	if off < 0 || off > len(e.src) {
		off = b.argsOff
	}
	return errAt(e.src, off, format, args...)
}

// parseArgs turns a block's raw argument text into AST expressions.
func (e *evaluator) parseArgs(b blockNode) ([]ast.Expr, *token.FileSet, *Error) {
	wrapped := argPrefix + b.rawArgs + ")"
	fset := token.NewFileSet()
	expr, err := parser.ParseExprFrom(fset, "", []byte(wrapped), 0)
	if err != nil {
		if list, ok := err.(scanner.ErrorList); ok && len(list) > 0 {
			pos := list[0].Pos
			return nil, nil, e.argErr(b, pos.Offset, "invalid arguments to @components.%s: %s", b.name, list[0].Msg)
		}
		return nil, nil, errAt(e.src, b.argsOff, "invalid arguments to @components.%s: %v", b.name, err)
	}
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return nil, nil, errAt(e.src, b.argsOff, "invalid arguments to @components.%s", b.name)
	}
	return call.Args, fset, nil
}

// off converts an AST position (within the wrapped expression) to a
// snippet byte offset for error reporting.
func (e *evaluator) off(b blockNode, fset *token.FileSet, pos token.Pos) int {
	return b.argsOff + fset.Position(pos).Offset - len(argPrefix)
}

func (e *evaluator) exprErr(b blockNode, fset *token.FileSet, pos token.Pos, format string, args ...any) *Error {
	return errAt(e.src, e.off(b, fset, pos), format, args...)
}

// value evaluates a whitelisted literal expression into the wanted type.
func (e *evaluator) value(b blockNode, fset *token.FileSet, x ast.Expr, want reflect.Type) (reflect.Value, *Error) {
	switch v := x.(type) {
	case *ast.BasicLit:
		switch v.Kind {
		case token.STRING:
			if strings.HasPrefix(v.Value, "`") {
				return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "raw `…` strings are not supported — use interpreted \"…\" strings")
			}
			s, err := strconv.Unquote(v.Value)
			if err != nil {
				return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "invalid string literal")
			}
			return convertTo(reflect.ValueOf(s), want, e, b, fset, v.Pos())
		case token.INT:
			n, err := strconv.Atoi(v.Value)
			if err != nil {
				return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "invalid integer")
			}
			return convertTo(reflect.ValueOf(n), want, e, b, fset, v.Pos())
		}
		return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "only string, int and bool literals are supported")

	case *ast.UnaryExpr:
		if v.Op == token.SUB {
			if lit, ok := v.X.(*ast.BasicLit); ok && lit.Kind == token.INT {
				n, err := strconv.Atoi(lit.Value)
				if err == nil {
					return convertTo(reflect.ValueOf(-n), want, e, b, fset, v.Pos())
				}
			}
		}
		return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "unsupported expression")

	case *ast.Ident:
		switch v.Name {
		case "true", "false":
			return convertTo(reflect.ValueOf(v.Name == "true"), want, e, b, fset, v.Pos())
		case "nil":
			switch want.Kind() {
			case reflect.Slice, reflect.Map, reflect.Interface, reflect.Pointer, reflect.Func:
				return reflect.Zero(want), nil
			}
			return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "nil is not valid for %s", want)
		}
		return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "unknown identifier %q — did you mean components.%s?", v.Name, v.Name)

	case *ast.SelectorExpr:
		pkg, ok := v.X.(*ast.Ident)
		if !ok || pkg.Name != "components" {
			return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "only components.* constants are supported here")
		}
		cv, ok := Consts[v.Sel.Name]
		if !ok {
			return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "unknown constant components.%s%s", v.Sel.Name, constSuggestions(want))
		}
		return convertTo(reflect.ValueOf(cv), want, e, b, fset, v.Pos())

	case *ast.CompositeLit:
		return e.composite(b, fset, v, want)
	}
	return reflect.Value{}, e.exprErr(b, fset, x.Pos(), "unsupported expression — use literals, components.* constants, or composite literals")
}

// composite evaluates struct, slice and templ.Attributes literals.
func (e *evaluator) composite(b blockNode, fset *token.FileSet, lit *ast.CompositeLit, want reflect.Type) (reflect.Value, *Error) {
	switch t := lit.Type.(type) {
	case nil:
		// Elided element type inside a typed slice literal.
		if want == nil || want.Kind() != reflect.Struct {
			return reflect.Value{}, e.exprErr(b, fset, lit.Pos(), "composite literal needs a type here")
		}
		return e.buildStruct(b, fset, lit, want)

	case *ast.SelectorExpr:
		name, err := qualifiedName(t)
		if err != nil {
			return reflect.Value{}, e.exprErr(b, fset, lit.Pos(), "unsupported composite literal type")
		}
		if name == "templ.Attributes" {
			return e.buildAttrs(b, fset, lit)
		}
		typ, ok := Types[name]
		if !ok {
			return reflect.Value{}, e.exprErr(b, fset, lit.Pos(), "unknown type %s", name)
		}
		return e.buildStruct(b, fset, lit, typ)

	case *ast.ArrayType:
		elemSel, ok := t.Elt.(*ast.SelectorExpr)
		if !ok {
			return reflect.Value{}, e.exprErr(b, fset, lit.Pos(), "slice literals must use a components.* element type")
		}
		name, err := qualifiedName(elemSel)
		if err != nil {
			return reflect.Value{}, e.exprErr(b, fset, lit.Pos(), "unsupported slice element type")
		}
		elemType, ok := Types[name]
		if !ok {
			return reflect.Value{}, e.exprErr(b, fset, lit.Pos(), "unknown type %s", name)
		}
		if len(lit.Elts) > maxSliceLen {
			return reflect.Value{}, e.exprErr(b, fset, lit.Pos(), "slice literal too long (max %d elements)", maxSliceLen)
		}
		out := reflect.MakeSlice(reflect.SliceOf(elemType), 0, len(lit.Elts))
		for _, el := range lit.Elts {
			ev, err2 := e.value(b, fset, el, elemType)
			if err2 != nil {
				return reflect.Value{}, err2
			}
			out = reflect.Append(out, ev)
		}
		if want != nil && want.Kind() == reflect.Slice && out.Type().AssignableTo(want) {
			return out, nil
		}
		if want == nil {
			return out, nil
		}
		if out.Type().AssignableTo(want) {
			return out, nil
		}
		return reflect.Value{}, e.exprErr(b, fset, lit.Pos(), "%s cannot be used as %s", out.Type(), want)
	}
	return reflect.Value{}, e.exprErr(b, fset, lit.Pos(), "unsupported composite literal")
}

// buildStruct fills a props/item struct from a composite literal.
func (e *evaluator) buildStruct(b blockNode, fset *token.FileSet, lit *ast.CompositeLit, t reflect.Type) (reflect.Value, *Error) {
	out := reflect.New(t).Elem()
	for _, el := range lit.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			return reflect.Value{}, e.exprErr(b, fset, el.Pos(), "%s fields must be written as Name: value", t.Name())
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return reflect.Value{}, e.exprErr(b, fset, kv.Pos(), "field names must be identifiers")
		}
		field, ok := t.FieldByName(key.Name)
		if !ok {
			return reflect.Value{}, e.exprErr(b, fset, kv.Pos(), "unknown field %q in %s — available: %s", key.Name, t.Name(), fieldList(t))
		}
		if field.Type == templComponentType {
			return reflect.Value{}, e.exprErr(b, fset, kv.Pos(), "field %q holds a templ.Component and cannot be set from a snippet", key.Name)
		}
		fv, err := e.value(b, fset, kv.Value, field.Type)
		if err != nil {
			return reflect.Value{}, err
		}
		out.FieldByIndex(field.Index).Set(fv)
	}
	return out, nil
}

// buildAttrs evaluates a templ.Attributes{...} literal under the
// attribute security policy.
func (e *evaluator) buildAttrs(b blockNode, fset *token.FileSet, lit *ast.CompositeLit) (reflect.Value, *Error) {
	if len(lit.Elts) > maxAttrs {
		return reflect.Value{}, e.exprErr(b, fset, lit.Pos(), "too many attributes (max %d)", maxAttrs)
	}
	attrs := templ.Attributes{}
	for _, el := range lit.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			return reflect.Value{}, e.exprErr(b, fset, el.Pos(), "templ.Attributes entries must be \"name\": value")
		}
		klit, ok := kv.Key.(*ast.BasicLit)
		if !ok || klit.Kind != token.STRING {
			return reflect.Value{}, e.exprErr(b, fset, kv.Pos(), "attribute names must be string literals")
		}
		key, err := strconv.Unquote(klit.Value)
		if err != nil {
			return reflect.Value{}, e.exprErr(b, fset, kv.Pos(), "invalid attribute name")
		}
		var val any
		switch v := kv.Value.(type) {
		case *ast.BasicLit:
			if v.Kind != token.STRING {
				return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "attribute values must be strings or booleans")
			}
			s, uerr := strconv.Unquote(v.Value)
			if uerr != nil {
				return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "invalid attribute value")
			}
			val = s
		case *ast.Ident:
			if v.Name != "true" && v.Name != "false" {
				return reflect.Value{}, e.exprErr(b, fset, v.Pos(), "attribute values must be strings or booleans")
			}
			val = v.Name == "true"
		default:
			return reflect.Value{}, e.exprErr(b, fset, kv.Value.Pos(), "attribute values must be strings or booleans")
		}
		if perr := checkAttr(key, val); perr != "" {
			return reflect.Value{}, e.exprErr(b, fset, kv.Pos(), "%s", perr)
		}
		attrs[key] = val
	}
	return reflect.ValueOf(attrs), nil
}

// convertTo assigns/converts v to the wanted type with friendly errors.
func convertTo(v reflect.Value, want reflect.Type, e *evaluator, b blockNode, fset *token.FileSet, pos token.Pos) (reflect.Value, *Error) {
	if want == nil {
		return v, nil
	}
	if v.Type().AssignableTo(want) {
		return v, nil
	}
	if v.Type().ConvertibleTo(want) && v.Kind() == want.Kind() {
		return v.Convert(want), nil
	}
	// interface{} targets (templ.Attributes values) accept anything.
	if want.Kind() == reflect.Interface && want.NumMethod() == 0 {
		return v, nil
	}
	return reflect.Value{}, e.exprErr(b, fset, pos, "%s value cannot be used as %s", v.Type(), want)
}

func qualifiedName(sel *ast.SelectorExpr) (string, error) {
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", fmt.Errorf("not qualified")
	}
	return pkg.Name + "." + sel.Sel.Name, nil
}

// fieldList names a struct's settable fields for error messages.
func fieldList(t reflect.Type) string {
	var names []string
	for i := 0; i < t.NumField(); i++ {
		names = append(names, t.Field(i).Name)
	}
	return strings.Join(names, ", ")
}

// constSuggestions lists constants assignable to the wanted type.
func constSuggestions(want reflect.Type) string {
	if want == nil {
		return ""
	}
	var names []string
	for name, v := range Consts {
		if reflect.TypeOf(v).AssignableTo(want) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return " — available: " + strings.Join(names, " | ")
}
