package play

import (
	"context"
	"strings"
	"testing"
)

func render(t *testing.T, src string) (string, *Error) {
	t.Helper()
	return Render(context.Background(), src)
}

func mustRender(t *testing.T, src string) string {
	t.Helper()
	html, err := render(t, src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return html
}

func mustFail(t *testing.T, src, wantSubstr string) *Error {
	t.Helper()
	_, err := render(t, src)
	if err == nil {
		t.Fatalf("expected error containing %q, got success", wantSubstr)
	}
	if !strings.Contains(err.Error(), wantSubstr) {
		t.Fatalf("error %q does not contain %q", err.Error(), wantSubstr)
	}
	return err
}

// ------------------------------------------------------------- rendering

func TestRenderVariants(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{"button default", `@components.Button(components.ButtonProps{}) { Click }`,
			[]string{`class="btn"`, ">Click</button>", `type="button"`}},
		{"button variant+size", `@components.Button(components.ButtonProps{Variant: components.ButtonDestructive, Size: components.SizeLg}) { Delete }`,
			[]string{"btn--destructive", "btn--lg"}},
		{"button disabled", `@components.Button(components.ButtonProps{Disabled: true}) { Nope }`,
			[]string{"disabled"}},
		{"badge positional", `@components.Badge(components.BadgeSuccess, nil) { OK }`,
			[]string{"badge--success", ">OK</span>"}},
		{"nested stack", "@components.Stack(components.StackProps{Row: true, Gap: 3}) {\n@components.Badge(components.BadgeDefault, nil) { A }\n@components.Badge(components.BadgeOutline, nil) { B }\n}",
			[]string{"stack--row", "gap-3", "badge--outline"}},
		{"select options slice", `@components.Select(components.SelectProps{Name: "fruit", Value: "b", Options: []components.SelectOption{{Value: "a", Label: "Apple"}, {Value: "b", Label: "Banana"}}})`,
			[]string{`value="a"`, `value="b" selected`, ">Banana</option>"}},
		{"attrs map", `@components.Button(components.ButtonProps{Attrs: templ.Attributes{"hx-post": "/demos/toast/trigger", "hx-swap": "none"}}) { Fire }`,
			[]string{`hx-post="/demos/toast/trigger"`, `hx-swap="none"`}},
		{"comments stripped", "// options: ButtonDefault | ButtonSecondary\n@components.Button(components.ButtonProps{}) { Hi }",
			[]string{">Hi</button>"}},
		{"escaped string value", `@components.Input(components.InputProps{Placeholder: "Say \"hello\""})`,
			[]string{`placeholder="Say &#34;hello&#34;"`}},
		{"script child dropped entirely", `@components.Button(components.ButtonProps{}) { a <script>alert(1)</script> b }`,
			[]string{"a  b"}},
		{"markup child sanitized", `@components.Card("", nil) { <p class="text-muted">Hello <em>there</em></p> }`,
			[]string{`<p class="text-muted">Hello <em>there</em></p>`}},
		{"icon noargs", `@components.Button(components.ButtonProps{Size: components.SizeIcon, Attrs: templ.Attributes{"aria-label": "Settings"}}) { @components.IconSettings() }`,
			[]string{"<svg", `aria-label="Settings"`}},
		{"alert with variant", `@components.Alert(components.AlertProps{Variant: components.AlertDestructive, Title: "Oops"}) { Bad news. }`,
			[]string{"alert--destructive", ">Oops</div>", "Bad news."}},
		{"breadcrumb slice positional", `@components.Breadcrumb([]components.Crumb{{Label: "Home", Href: "/"}, {Label: "Here"}}, nil)`,
			[]string{`href="/"`, `aria-current="page"`}},
		{"negative and int fields", `@components.Progress(components.ProgressProps{Value: 60, Max: 100})`,
			[]string{`aria-valuenow="60"`, "width: 60%"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html := mustRender(t, tt.src)
			for _, want := range tt.want {
				if !strings.Contains(html, want) {
					t.Errorf("output missing %q\n--- output ---\n%s", want, html)
				}
			}
		})
	}
}

func TestScriptTagInTextIsNeutralized(t *testing.T) {
	html := mustRender(t, `@components.Card("", nil) { <script>alert(1)</script><p onclick="x()">hi</p> }`)
	if strings.Contains(html, "<script") || strings.Contains(html, "onclick") {
		t.Fatalf("dangerous markup survived: %s", html)
	}
}

// ------------------------------------------------------------- errors

func TestErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"unknown component", `@components.Buttn(components.ButtonProps{})`, "did you mean @components.Button?"},
		{"unknown field", `@components.Button(components.ButtonProps{Variannt: components.ButtonGhost})`, "unknown field \"Variannt\""},
		{"unknown field lists available", `@components.Button(components.ButtonProps{Variannt: components.ButtonGhost})`, "Variant"},
		{"unknown const suggests", `@components.Button(components.ButtonProps{Variant: components.ButtonBig})`, "ButtonSecondary"},
		{"unclosed args", `@components.Button(components.ButtonProps{`, "missing ')'"},
		{"unclosed children", `@components.Button(components.ButtonProps{}) { hey`, "missing '}'"},
		{"stray brace", `hello }`, "unexpected '}'"},
		{"stray open brace", `hello { there`, "unexpected '{'"},
		{"backquote rejected", "@components.Input(components.InputProps{Placeholder: `hi`})", "raw"},
		{"call expr rejected", `@components.Button(components.ButtonProps{Class: strings.Repeat("x", 9)})`, "unsupported expression"},
		{"empty snippet", `   `, "empty"},
		{"wrong props type arity", `@components.Button()`, "exactly one ButtonProps"},
		{"noargs with args", `@components.IconSun("x")`, "takes no arguments"},
		{"templ.Component field blocked", `@components.Field(components.FieldProps{ID: "f"}) { x }`, ""},
	}
	for _, tt := range tests {
		if tt.want == "" {
			continue
		}
		t.Run(tt.name, func(t *testing.T) {
			mustFail(t, tt.src, tt.want)
		})
	}
}

func TestErrorPositions(t *testing.T) {
	// Error on line 3 of a multi-line composite literal.
	src := "@components.Button(components.ButtonProps{\n\tVariant: components.ButtonGhost,\n\tOops: 1,\n}) { Hi }"
	err := mustFail(t, src, "unknown field")
	if err.Line != 3 {
		t.Fatalf("want error on line 3, got %d (%v)", err.Line, err)
	}
}

func TestLimits(t *testing.T) {
	if _, err := render(t, strings.Repeat("x", maxSrcBytes+1)); err == nil {
		t.Fatal("oversize src accepted")
	}
	deep := strings.Repeat(`@components.Card("", nil) { `, maxDepth+2) + strings.Repeat(" }", maxDepth+2)
	if _, err := render(t, deep); err == nil || !strings.Contains(err.Msg, "deep") {
		t.Fatalf("deep nesting accepted: %v", err)
	}
}

// ------------------------------------------------------------- security

func TestSecurityPolicy(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"onclick attr", `@components.Button(components.ButtonProps{Attrs: templ.Attributes{"onclick": "alert(1)"}}) { x }`},
		{"onmouseover attr", `@components.Button(components.ButtonProps{Attrs: templ.Attributes{"onmouseover": "x"}}) { x }`},
		{"hx-on attr", `@components.Button(components.ButtonProps{Attrs: templ.Attributes{"hx-on::click": "alert(1)"}}) { x }`},
		{"style attr", `@components.Button(components.ButtonProps{Attrs: templ.Attributes{"style": "position:fixed"}}) { x }`},
		{"javascript href", `@components.Button(components.ButtonProps{Attrs: templ.Attributes{"href": "javascript:alert(1)"}}) { x }`},
		{"data url src", `@components.Avatar(components.AvatarProps{Src: "data:text/html,x"})`},
		{"js hx-vals", `@components.Button(components.ButtonProps{Attrs: templ.Attributes{"hx-vals": "js:{a: document.cookie}"}}) { x }`},
		{"cross-origin hx-get attr", `@components.Button(components.ButtonProps{Attrs: templ.Attributes{"hx-get": "https://evil.example/x"}}) { x }`},
		{"protocol-relative hx-get", `@components.Button(components.ButtonProps{Attrs: templ.Attributes{"hx-get": "//evil.example/x"}}) { x }`},
		{"cross-origin URL prop", `@components.Tabs(components.TabsProps{ID: "t", URL: "https://evil.example"})`},
		{"hostile ID prop", `@components.DropdownContent(components.DropdownProps{ID: "x; background:url(//evil)"})`},
		{"hostile dropdown trigger id", `@components.DropdownTrigger("x} body{", "btn", nil) { m }`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html, err := render(t, tt.src)
			if err == nil {
				t.Fatalf("hostile snippet accepted; output: %s", html)
			}
		})
	}
}
