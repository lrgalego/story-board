package play

import (
	"context"
	"strings"
	"testing"
)

// The prop matrix: every optional field, enum value and variant of every
// registered component, asserted against the emitted markup. Cases go
// through play.Render (the playground evaluator), so each one doubles as
// a whitelist-registry test and is copy-pasteable into the docs
// playground for eyeballing.

type matrixCase struct {
	name     string
	src      string
	contains []string
	excludes []string
}

var matrix = map[string][]matrixCase{
	"Button": {
		{"default", `@components.Button(components.ButtonProps{}) { Go }`,
			[]string{`class="btn"`, `type="button"`, ">Go</button>"}, []string{"btn--"}},
		{"secondary", `@components.Button(components.ButtonProps{Variant: components.ButtonSecondary}) { x }`,
			[]string{"btn--secondary"}, nil},
		{"destructive", `@components.Button(components.ButtonProps{Variant: components.ButtonDestructive}) { x }`,
			[]string{"btn--destructive"}, nil},
		{"outline", `@components.Button(components.ButtonProps{Variant: components.ButtonOutline}) { x }`,
			[]string{"btn--outline"}, nil},
		{"ghost", `@components.Button(components.ButtonProps{Variant: components.ButtonGhost}) { x }`,
			[]string{"btn--ghost"}, nil},
		{"link", `@components.Button(components.ButtonProps{Variant: components.ButtonLink}) { x }`,
			[]string{"btn--link"}, nil},
		{"size sm", `@components.Button(components.ButtonProps{Size: components.SizeSm}) { x }`,
			[]string{"btn--sm"}, nil},
		{"size lg", `@components.Button(components.ButtonProps{Size: components.SizeLg}) { x }`,
			[]string{"btn--lg"}, nil},
		{"size icon", `@components.Button(components.ButtonProps{Size: components.SizeIcon}) { x }`,
			[]string{"btn--icon"}, nil},
		{"disabled", `@components.Button(components.ButtonProps{Disabled: true}) { x }`,
			[]string{" disabled"}, nil},
		{"type submit", `@components.Button(components.ButtonProps{Type: "submit"}) { x }`,
			[]string{`type="submit"`}, nil},
		{"class merge", `@components.Button(components.ButtonProps{Variant: components.ButtonGhost, Class: "extra"}) { x }`,
			[]string{`class="btn btn--ghost extra"`}, nil},
		{"attrs passthrough", `@components.Button(components.ButtonProps{Attrs: templ.Attributes{"data-x": "1", "aria-label": "y"}}) { x }`,
			[]string{`data-x="1"`, `aria-label="y"`}, nil},
	},
	"Input": {
		{"defaults", `@components.Input(components.InputProps{Name: "n"})`,
			[]string{`type="text"`, `name="n"`, `class="input"`}, []string{"aria-invalid"}},
		{"typed+value+placeholder", `@components.Input(components.InputProps{Type: "email", Value: "a@b.c", Placeholder: "mail"})`,
			[]string{`type="email"`, `value="a@b.c"`, `placeholder="mail"`}, nil},
		{"invalid", `@components.Input(components.InputProps{Invalid: true})`,
			[]string{`aria-invalid="true"`}, nil},
		{"disabled+id+class", `@components.Input(components.InputProps{ID: "x1", Disabled: true, Class: "c"})`,
			[]string{`id="x1"`, " disabled", `class="input c"`}, nil},
	},
	"Textarea": {
		{"default rows", `@components.Textarea(components.TextareaProps{})`,
			[]string{`rows="3"`, "textarea"}, nil},
		{"custom", `@components.Textarea(components.TextareaProps{Rows: 6, Value: "body", Invalid: true, ID: "t1"})`,
			[]string{`rows="6"`, ">body</textarea>", `aria-invalid="true"`, `id="t1"`}, nil},
	},
	"Label": {
		{"for", `@components.Label(components.LabelProps{For: "tgt"}) { Name }`,
			[]string{`for="tgt"`, ">Name"}, nil},
	},
	"Select": {
		{"placeholder selected when empty", `@components.Select(components.SelectProps{Name: "s", Placeholder: "Pick", Options: []components.SelectOption{{Value: "a", Label: "A"}}})`,
			[]string{`<option value="" disabled selected`, ">Pick</option>", `value="a"`}, nil},
		{"value selects option", `@components.Select(components.SelectProps{Name: "s", Value: "b", Options: []components.SelectOption{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}})`,
			[]string{`value="b" selected`}, []string{`value="a" selected`}},
		{"option disabled", `@components.Select(components.SelectProps{Options: []components.SelectOption{{Value: "a", Label: "A", Disabled: true}}})`,
			[]string{`value="a" disabled`}, nil},
		{"invalid+disabled", `@components.Select(components.SelectProps{Invalid: true, Disabled: true})`,
			[]string{`aria-invalid="true"`, " disabled"}, nil},
	},
	"Checkbox": {
		{"default value on", `@components.Checkbox(components.CheckboxProps{Name: "c"})`,
			[]string{`value="on"`, `type="checkbox"`}, []string{" checked"}},
		{"checked custom value", `@components.Checkbox(components.CheckboxProps{Name: "c", Value: "yes", Checked: true, ID: "cb"})`,
			[]string{`value="yes"`, " checked", `id="cb"`}, nil},
		{"disabled", `@components.Checkbox(components.CheckboxProps{Disabled: true})`,
			[]string{" disabled"}, nil},
	},
	"RadioGroup": {
		{"value checks item", `@components.RadioGroup(components.RadioGroupProps{Name: "p", Value: "b", Items: []components.RadioItem{{Value: "a", Label: "A"}, {Value: "b", Label: "B", Description: "desc"}}})`,
			[]string{`role="radiogroup"`, `value="b" checked`, "radio-group__description", ">desc<"},
			[]string{`value="a" checked`}},
		{"disabled item", `@components.RadioGroup(components.RadioGroupProps{Name: "p", Items: []components.RadioItem{{Value: "a", Label: "A", Disabled: true}}})`,
			[]string{"radio-group__item--disabled", " disabled"}, nil},
	},
	"Switch": {
		{"role and states", `@components.Switch(components.SwitchProps{Name: "s", Checked: true, ID: "sw"})`,
			[]string{`role="switch"`, " checked", `id="sw"`, `class="switch"`}, nil},
		{"disabled", `@components.Switch(components.SwitchProps{Disabled: true})`,
			[]string{" disabled"}, nil},
	},
	"Field": {
		{"label+help", `@components.Field(components.FieldProps{ID: "f1", Label: "Name", For: "in1", Help: "hint"}) { x }`,
			[]string{`id="f1"`, `for="in1"`, ">Name</label>", "field__help", ">hint</p>"}, []string{"field__error"}},
		{"error wins over help", `@components.Field(components.FieldProps{ID: "f2", Error: "bad", Help: "hint"}) { x }`,
			[]string{"field__error", ">bad</p>"}, []string{"field__help", "hint"}},
		{"oob", `@components.Field(components.FieldProps{ID: "f3", OOB: true}) { x }`,
			[]string{`hx-swap-oob="outerHTML"`}, nil},
	},
	"Layout": {
		{"container", `@components.Container("wide") { x }`,
			[]string{`class="container wide"`}, nil},
		{"grid cols", `@components.Grid(components.GridProps{Cols: 2, ColsMd: 3, ColsLg: 6, Gap: 4, Class: "g"}) { x }`,
			[]string{"grid--cols-2", "grid--md-cols-3", "grid--lg-cols-6", "gap-4", " g\""}, nil},
		{"stack row", `@components.Stack(components.StackProps{Row: true, Wrap: true, Gap: 3, Align: "center", Justify: "between"}) { x }`,
			[]string{"stack--row", "stack--wrap", "gap-3", "stack--align-center", "stack--justify-between"}, nil},
		{"stack column default", `@components.Stack(components.StackProps{}) { x }`,
			[]string{`class="stack"`}, []string{"stack--row"}},
	},
	"Card": {
		{"composition", `@components.Card("cc", nil) { @components.CardHeader() { @components.CardTitle() { T } @components.CardDescription() { D } } @components.CardContent() { C } @components.CardFooter() { F } }`,
			[]string{`class="card cc"`, "card__header", "card__title", ">T</h3>", "card__description", "card__content", "card__footer"}, nil},
	},
	"Separator": {
		{"horizontal", `@components.Separator("", nil)`,
			[]string{`aria-orientation="horizontal"`, `role="separator"`}, []string{"separator--vertical"}},
		{"vertical", `@components.Separator("vertical", nil)`,
			[]string{"separator--vertical", `aria-orientation="vertical"`}, nil},
	},
	"Badge": {
		{"default", `@components.Badge(components.BadgeDefault, nil) { b }`, []string{`class="badge"`}, []string{"badge--"}},
		{"secondary", `@components.Badge(components.BadgeSecondary, nil) { b }`, []string{"badge--secondary"}, nil},
		{"destructive", `@components.Badge(components.BadgeDestructive, nil) { b }`, []string{"badge--destructive"}, nil},
		{"success", `@components.Badge(components.BadgeSuccess, nil) { b }`, []string{"badge--success"}, nil},
		{"outline", `@components.Badge(components.BadgeOutline, nil) { b }`, []string{"badge--outline"}, nil},
	},
	"Alert": {
		{"default has info icon", `@components.Alert(components.AlertProps{Title: "T"}) { d }`,
			[]string{`role="alert"`, "alert__icon", "<svg", ">T</div>", "alert__description"}, []string{"alert--"}},
		{"destructive", `@components.Alert(components.AlertProps{Variant: components.AlertDestructive}) { d }`,
			[]string{"alert--destructive"}, nil},
		{"success", `@components.Alert(components.AlertProps{Variant: components.AlertSuccess}) { d }`,
			[]string{"alert--success"}, nil},
	},
	"Avatar": {
		{"image", `@components.Avatar(components.AvatarProps{Src: "/static/images/img-1.svg", Alt: "a"})`,
			[]string{"avatar__image", `src="/static/images/img-1.svg"`, `alt="a"`}, []string{"avatar__fallback"}},
		{"fallback+sizes", `@components.Avatar(components.AvatarProps{Fallback: "AL", Size: "lg", Alt: "Ada"})`,
			[]string{"avatar--lg", "avatar__fallback", ">AL</span>", "visually-hidden"}, []string{"<img"}},
		{"small", `@components.Avatar(components.AvatarProps{Fallback: "x", Size: "sm"})`,
			[]string{"avatar--sm"}, nil},
	},
	"Skeleton": {
		{"class", `@components.Skeleton("skeleton--avatar")`,
			[]string{`class="skeleton skeleton--avatar"`}, nil},
	},
	"Progress": {
		{"value", `@components.Progress(components.ProgressProps{Value: 60})`,
			[]string{`role="progressbar"`, `aria-valuenow="60"`, `aria-valuemax="100"`, "width: 60%"}, nil},
		{"custom max", `@components.Progress(components.ProgressProps{Value: 3, Max: 4})`,
			[]string{`aria-valuemax="4"`, "width: 75%"}, nil},
		{"clamped", `@components.Progress(components.ProgressProps{Value: 150})`,
			[]string{"width: 100%"}, nil},
	},
	"Breadcrumb": {
		{"links and current", `@components.Breadcrumb([]components.Crumb{{Label: "Home", Href: "/"}, {Label: "Here"}}, nil)`,
			[]string{`href="/"`, "breadcrumb__link", `aria-current="page"`, ">Here</span>", "breadcrumb__separator"}, nil},
	},
	"Table": {
		{"structure", `@components.Table(nil) { @components.TableHeader() { @components.TableRow(nil) { @components.TableHead(nil) { H } } } @components.TableBody() { @components.TableRow(nil) { @components.TableCell(nil) { C } } } @components.TableCaption() { cap } }`,
			[]string{"table-wrap", "table__header", "table__head", "table__body", "table__cell", "table__caption"}, nil},
		{"sortable head asc flips to desc", `@components.SortableHead(components.SortableHeadProps{Label: "Name", Column: "name", Sort: "name", Dir: "asc", URL: "/demos/table", Target: "#t"})`,
			[]string{"table__sort--active", "sort=name&amp;dir=desc"}, nil},
		{"sortable head inactive", `@components.SortableHead(components.SortableHeadProps{Label: "Role", Column: "role", Sort: "name", Dir: "asc", URL: "/demos/table", Target: "#t"})`,
			[]string{"sort=role&amp;dir=asc"}, []string{"table__sort--active"}},
	},
	"Tabs": {
		{"active + urls", `@components.Tabs(components.TabsProps{ID: "tt", Active: "b", Tabs: []components.Tab{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}, URL: "/demos/tabs", PushURL: true}) { body }`,
			[]string{`id="tt"`, `aria-selected="false"`, `aria-selected="true"`, "tabs__trigger--active", `hx-get="/demos/tabs?tab=a"`, `hx-push-url="true"`, "tabs__panel"}, nil},
	},
	"TabPanel": {
		{"active + urls", `@components.TabPanel(components.TabPanelProps{ID: "tp", Active: "a", Tabs: []components.Tab{{Value: "a", Label: "A"}}, URL: "/demos/tab-panel"}) { body }`,
			[]string{"tabpanel__trigger--active", `hx-get="/demos/tab-panel?tab=a"`, "tabpanel__panel"}, []string{"hx-push-url"}},
	},
	"Pagination": {
		{"small total lists all", `@components.Pagination(components.PaginationProps{Page: 2, TotalPages: 3, URL: "/demos/table", Target: "#t"})`,
			[]string{`aria-current="page"`, "pagination__link--current", "page=1", "page=3"}, []string{"…"}},
		{"middle window has ellipses", `@components.Pagination(components.PaginationProps{Page: 6, TotalPages: 12, URL: "/demos/table", Target: "#t"})`,
			[]string{"…", "page=5", "page=7", "page=12"}, nil},
		{"first page disables prev", `@components.Pagination(components.PaginationProps{Page: 1, TotalPages: 5, URL: "/demos/table", Target: "#t"})`,
			[]string{"pagination__link--disabled"}, nil},
		{"extra preserved", `@components.Pagination(components.PaginationProps{Page: 1, TotalPages: 5, URL: "/demos/table", Extra: "&sort=name", Target: "#t", PushURL: true})`,
			[]string{"page=2&amp;sort=name", `hx-push-url="true"`}, nil},
	},
	"Toast": {
		{"inline default", `@components.Toast(components.ToastProps{Title: "T", Description: "D"})`,
			[]string{`class="toast"`, "toast__title", "toast__countdown", "--toast-duration: 5s", "load delay:5s", `aria-label="Dismiss"`}, []string{"hx-swap-oob"}},
		{"success oob custom duration", `@components.Toast(components.ToastProps{Variant: components.ToastSuccess, Title: "T", DurationSec: 2, OOB: true})`,
			[]string{"toast--success", `hx-swap-oob="afterbegin:#toast-region"`, "--toast-duration: 2s", "load delay:2s"}, nil},
		{"destructive", `@components.Toast(components.ToastProps{Variant: components.ToastDestructive, Title: "T"})`,
			[]string{"toast--destructive"}, nil},
	},
	"Dropdown": {
		{"family", `@components.DropdownTrigger("m1", "btn", nil) { open } @components.DropdownContent(components.DropdownProps{ID: "m1", Align: "end"}) { @components.DropdownLabel() { L } @components.DropdownItem(nil) { I } @components.DropdownSeparator() }`,
			[]string{`popovertarget="m1"`, "anchor-name: --m1", `id="m1"`, `popover="auto"`, "dropdown--end", "dropdown__label", "dropdown__item", "dropdown__separator", "position-anchor: --m1"}, nil},
	},
	"Sidebar": {
		{"groups and active", `@components.Sidebar(components.SidebarProps{ID: "nav1", FilterURL: "/demos/sidebar", Groups: []components.SidebarGroup{{Label: "G", Items: []components.SidebarItem{{Label: "A", Href: "/x", Active: true}, {Label: "B", Href: "/y"}}}}})`,
			[]string{"sidebar__filter-input", `id="nav1-nav"`, "sidebar__group-label", "sidebar__link--active", `aria-current="page"`, `hx-get="/demos/sidebar"`, `hx-include="#nav1-filter"`}, nil},
		{"filter empty state", `@components.Sidebar(components.SidebarProps{ID: "nav2", FilterURL: "/demos/sidebar", Query: "zzz", Groups: []components.SidebarGroup{{Label: "G", Items: []components.SidebarItem{{Label: "A", Href: "/x"}}}}})`,
			[]string{"sidebar__empty", "No matches"}, []string{"sidebar__link"}},
	},
	"ImageThumbs": {
		{"grid", `@components.ImageThumbs(components.ImageThumbsProps{URL: "/demos/viewer", Images: []components.ViewerImage{{Src: "/static/images/img-1.svg", Caption: "one"}, {Src: "/static/images/img-2.svg", Thumb: "/static/images/img-3.svg"}}})`,
			[]string{`hx-get="/demos/viewer?img=0"`, `hx-get="/demos/viewer?img=1"`, `src="/static/images/img-1.svg"`, `src="/static/images/img-3.svg"`, `hx-target="#modal-root"`}, nil},
	},
	"Board": {
		{"column open with status", `@components.Board("bb", nil) { @components.BoardColumn(components.BoardColumnProps{ID: "c1", Title: "T", Count: 2, Status: "ok", StatusVariant: components.BadgeSuccess, Open: true}) { @components.BoardTicket(nil) { t } } }`,
			[]string{`class="board bb"`, `id="c1-toggle"`, " checked", "board__column-count", ">2</span>", "badge--success", ">ok</span>", "board__ticket", "board__column-chevron"}, nil},
		{"collapsed default hides count zero", `@components.Board("", nil) { @components.BoardColumn(components.BoardColumnProps{ID: "c2", Title: "T"}) { x } }`,
			nil, []string{" checked", "board__column-count", "badge"}},
	},
	"Icons": {
		{"icon svg", `@components.IconCheck()`,
			[]string{"<svg", `stroke="currentColor"`, `class="icon"`}, nil},
	},
}

func TestPropMatrix(t *testing.T) {
	for component, cases := range matrix {
		for _, tc := range cases {
			t.Run(component+"/"+tc.name, func(t *testing.T) {
				html, err := Render(context.Background(), tc.src)
				if err != nil {
					t.Fatalf("render failed: %v", err)
				}
				for _, want := range tc.contains {
					if !strings.Contains(html, want) {
						t.Errorf("missing %q\n--- output ---\n%s", want, html)
					}
				}
				for _, bad := range tc.excludes {
					if strings.Contains(html, bad) {
						t.Errorf("unexpected %q\n--- output ---\n%s", bad, html)
					}
				}
			})
		}
	}
}
