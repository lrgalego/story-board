package play

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/a-h/templ"

	"story-board/internal/ui/components"
)

// The registry is the security whitelist: a snippet can only ever
// instantiate what is listed here, with literal values.

type Kind int

const (
	KindNoArgs Kind = iota
	KindProps
	KindPositional
)

type Entry struct {
	Kind      Kind
	PropsType reflect.Type   // KindProps
	ArgTypes  []reflect.Type // KindPositional
	Check     func(args []any) string // optional extra validation
	Render    func(args []any, children templ.Component) templ.Component
}

func propsEntry[T any](render func(T) templ.Component) Entry {
	return Entry{
		Kind:      KindProps,
		PropsType: reflect.TypeOf(*new(T)),
		Render: func(a []any, ch templ.Component) templ.Component {
			return withChildren(render(a[0].(T)), ch)
		},
	}
}

func noArgs(render func() templ.Component) Entry {
	return Entry{
		Kind: KindNoArgs,
		Render: func(_ []any, ch templ.Component) templ.Component {
			return withChildren(render(), ch)
		},
	}
}

var (
	stringT = reflect.TypeOf("")
	attrsT  = reflect.TypeOf(templ.Attributes(nil))
)

var Registry = map[string]Entry{
	// Form
	"Button":     propsEntry(components.Button),
	"Input":      propsEntry(components.Input),
	"Textarea":   propsEntry(components.Textarea),
	"Label":      propsEntry(components.Label),
	"Select":     propsEntry(components.Select),
	"Checkbox":   propsEntry(components.Checkbox),
	"RadioGroup": propsEntry(components.RadioGroup),
	"Switch":     propsEntry(components.Switch),
	"Field":      propsEntry(components.Field),

	// Layout
	"Container": {
		Kind: KindPositional, ArgTypes: []reflect.Type{stringT},
		Render: func(a []any, ch templ.Component) templ.Component {
			return withChildren(components.Container(a[0].(string)), ch)
		},
	},
	"Grid":  propsEntry(components.Grid),
	"Stack": propsEntry(components.Stack),
	"Card": {
		Kind: KindPositional, ArgTypes: []reflect.Type{stringT, attrsT},
		Render: func(a []any, ch templ.Component) templ.Component {
			return withChildren(components.Card(a[0].(string), a[1].(templ.Attributes)), ch)
		},
	},
	"Board": {
		Kind: KindPositional, ArgTypes: []reflect.Type{stringT, attrsT},
		Render: func(a []any, ch templ.Component) templ.Component {
			return withChildren(components.Board(a[0].(string), a[1].(templ.Attributes)), ch)
		},
	},
	"BoardColumn": propsEntry(components.BoardColumn),
	"BoardTicket": attrsOnly(components.BoardTicket),
	"CardHeader":      noArgs(components.CardHeader),
	"CardTitle":       noArgs(components.CardTitle),
	"CardDescription": noArgs(components.CardDescription),
	"CardContent":     noArgs(components.CardContent),
	"CardFooter":      noArgs(components.CardFooter),
	"Separator": {
		Kind: KindPositional, ArgTypes: []reflect.Type{stringT, attrsT},
		Render: func(a []any, ch templ.Component) templ.Component {
			return withChildren(components.Separator(a[0].(string), a[1].(templ.Attributes)), ch)
		},
	},

	// Display
	"Badge": {
		Kind: KindPositional,
		ArgTypes: []reflect.Type{
			reflect.TypeOf(components.BadgeVariant("")), attrsT,
		},
		Render: func(a []any, ch templ.Component) templ.Component {
			return withChildren(components.Badge(a[0].(components.BadgeVariant), a[1].(templ.Attributes)), ch)
		},
	},
	"Alert":  propsEntry(components.Alert),
	"Avatar": propsEntry(components.Avatar),
	"Skeleton": {
		Kind: KindPositional, ArgTypes: []reflect.Type{stringT},
		Render: func(a []any, ch templ.Component) templ.Component {
			return withChildren(components.Skeleton(a[0].(string)), ch)
		},
	},
	"Progress": propsEntry(components.Progress),
	"Breadcrumb": {
		Kind: KindPositional,
		ArgTypes: []reflect.Type{
			reflect.TypeOf([]components.Crumb(nil)), attrsT,
		},
		Render: func(a []any, ch templ.Component) templ.Component {
			return withChildren(components.Breadcrumb(a[0].([]components.Crumb), a[1].(templ.Attributes)), ch)
		},
	},
	"ImageThumbs": propsEntry(components.ImageThumbs),

	// Table
	"Table": {
		Kind: KindPositional, ArgTypes: []reflect.Type{attrsT},
		Render: func(a []any, ch templ.Component) templ.Component {
			return withChildren(components.Table(a[0].(templ.Attributes)), ch)
		},
	},
	"TableCaption": noArgs(components.TableCaption),
	"TableHeader":  noArgs(components.TableHeader),
	"TableBody":    noArgs(components.TableBody),
	"TableRow":     attrsOnly(components.TableRow),
	"TableHead":    attrsOnly(components.TableHead),
	"TableCell":    attrsOnly(components.TableCell),
	"SortableHead": propsEntry(components.SortableHead),

	// Navigation / server state
	"Tabs":       propsEntry(components.Tabs),
	"TabPanel":   propsEntry(components.TabPanel),
	"Pagination": propsEntry(components.Pagination),
	"Sidebar":    propsEntry(components.Sidebar),

	// Overlay / feedback
	"Toast": propsEntry(components.Toast),
	"DropdownTrigger": {
		Kind: KindPositional, ArgTypes: []reflect.Type{stringT, stringT, attrsT},
		// forID feeds a CSS anchor-name — keep it ident-safe.
		Check: func(a []any) string {
			if id := a[0].(string); id != "" && !identRe.MatchString(id) {
				return "the popover id may only contain letters, digits, dashes and underscores"
			}
			return ""
		},
		Render: func(a []any, ch templ.Component) templ.Component {
			return withChildren(components.DropdownTrigger(a[0].(string), a[1].(string), a[2].(templ.Attributes)), ch)
		},
	},
	"DropdownContent":   propsEntry(components.DropdownContent),
	"DropdownItem":      attrsOnly(components.DropdownItem),
	"DropdownLabel":     noArgs(components.DropdownLabel),
	"DropdownSeparator": noArgs(components.DropdownSeparator),

	// Icons (all no-arg)
	"IconSun": noArgs(components.IconSun), "IconMoon": noArgs(components.IconMoon),
	"IconX": noArgs(components.IconX), "IconCheck": noArgs(components.IconCheck),
	"IconChevronDown": noArgs(components.IconChevronDown), "IconChevronLeft": noArgs(components.IconChevronLeft),
	"IconChevronRight": noArgs(components.IconChevronRight), "IconChevronsUpDown": noArgs(components.IconChevronsUpDown),
	"IconArrowUp": noArgs(components.IconArrowUp), "IconArrowDown": noArgs(components.IconArrowDown),
	"IconSearch": noArgs(components.IconSearch), "IconInfo": noArgs(components.IconInfo),
	"IconAlertTriangle": noArgs(components.IconAlertTriangle), "IconCheckCircle": noArgs(components.IconCheckCircle),
	"IconBold": noArgs(components.IconBold), "IconItalic": noArgs(components.IconItalic),
	"IconUnderline": noArgs(components.IconUnderline), "IconStrikethrough": noArgs(components.IconStrikethrough),
	"IconList": noArgs(components.IconList), "IconListOrdered": noArgs(components.IconListOrdered),
	"IconEraser": noArgs(components.IconEraser), "IconMenu": noArgs(components.IconMenu),
	"IconSettings": noArgs(components.IconSettings),
}

// Deliberately NOT registered: Dialog/SidePanel/ImageLightbox (fullscreen
// overlays make no sense inline in a preview — their open-triggers are
// documented instead), Editor (ContentHTML renders raw), layout/base
// internals.

func attrsOnly(render func(templ.Attributes) templ.Component) Entry {
	return Entry{
		Kind: KindPositional, ArgTypes: []reflect.Type{attrsT},
		Render: func(a []any, ch templ.Component) templ.Component {
			return withChildren(render(a[0].(templ.Attributes)), ch)
		},
	}
}

// Types resolves qualified composite-literal type names.
var Types = map[string]reflect.Type{
	"components.ButtonProps":       reflect.TypeOf(components.ButtonProps{}),
	"components.InputProps":        reflect.TypeOf(components.InputProps{}),
	"components.TextareaProps":     reflect.TypeOf(components.TextareaProps{}),
	"components.LabelProps":        reflect.TypeOf(components.LabelProps{}),
	"components.SelectProps":       reflect.TypeOf(components.SelectProps{}),
	"components.SelectOption":      reflect.TypeOf(components.SelectOption{}),
	"components.CheckboxProps":     reflect.TypeOf(components.CheckboxProps{}),
	"components.RadioGroupProps":   reflect.TypeOf(components.RadioGroupProps{}),
	"components.RadioItem":         reflect.TypeOf(components.RadioItem{}),
	"components.SwitchProps":       reflect.TypeOf(components.SwitchProps{}),
	"components.FieldProps":        reflect.TypeOf(components.FieldProps{}),
	"components.AlertProps":        reflect.TypeOf(components.AlertProps{}),
	"components.AvatarProps":       reflect.TypeOf(components.AvatarProps{}),
	"components.ProgressProps":     reflect.TypeOf(components.ProgressProps{}),
	"components.Crumb":             reflect.TypeOf(components.Crumb{}),
	"components.BoardColumnProps":  reflect.TypeOf(components.BoardColumnProps{}),
	"components.GridProps":         reflect.TypeOf(components.GridProps{}),
	"components.StackProps":        reflect.TypeOf(components.StackProps{}),
	"components.Tab":               reflect.TypeOf(components.Tab{}),
	"components.TabsProps":         reflect.TypeOf(components.TabsProps{}),
	"components.TabPanelProps":     reflect.TypeOf(components.TabPanelProps{}),
	"components.PaginationProps":   reflect.TypeOf(components.PaginationProps{}),
	"components.ToastProps":        reflect.TypeOf(components.ToastProps{}),
	"components.DropdownProps":     reflect.TypeOf(components.DropdownProps{}),
	"components.SidebarProps":      reflect.TypeOf(components.SidebarProps{}),
	"components.SidebarGroup":      reflect.TypeOf(components.SidebarGroup{}),
	"components.SidebarItem":       reflect.TypeOf(components.SidebarItem{}),
	"components.ImageThumbsProps":  reflect.TypeOf(components.ImageThumbsProps{}),
	"components.ViewerImage":       reflect.TypeOf(components.ViewerImage{}),
	"components.SortableHeadProps": reflect.TypeOf(components.SortableHeadProps{}),
}

// Consts resolves components.* constant identifiers.
var Consts = map[string]any{
	"ButtonDefault":     components.ButtonDefault,
	"ButtonSecondary":   components.ButtonSecondary,
	"ButtonDestructive": components.ButtonDestructive,
	"ButtonOutline":     components.ButtonOutline,
	"ButtonGhost":       components.ButtonGhost,
	"ButtonLink":        components.ButtonLink,
	"SizeDefault":       components.SizeDefault,
	"SizeSm":            components.SizeSm,
	"SizeLg":            components.SizeLg,
	"SizeIcon":          components.SizeIcon,
	"BadgeDefault":      components.BadgeDefault,
	"BadgeSecondary":    components.BadgeSecondary,
	"BadgeDestructive":  components.BadgeDestructive,
	"BadgeSuccess":      components.BadgeSuccess,
	"BadgeOutline":      components.BadgeOutline,
	"AlertDefault":      components.AlertDefault,
	"AlertDestructive":  components.AlertDestructive,
	"AlertSuccess":      components.AlertSuccess,
	"ToastDefault":      components.ToastDefault,
	"ToastSuccess":      components.ToastSuccess,
	"ToastDestructive":  components.ToastDestructive,
}

// componentSuggestion offers a near-miss hint for unknown components.
func componentSuggestion(name string) string {
	low := strings.ToLower(name)
	best, bestDist := "", 3 // suggest only within edit distance 2
	for reg := range Registry {
		if d := editDistance(low, strings.ToLower(reg)); d < bestDist {
			best, bestDist = reg, d
		}
	}
	if best == "" {
		return ""
	}
	return " — did you mean @components." + best + "?"
}

// editDistance is a plain Levenshtein distance (names are short).
func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, min(cur[j-1]+1, prev[j-1]+cost))
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

// ---------------------------------------------------------------------
// Props-value security validation
// ---------------------------------------------------------------------

var identRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// pathFields flow into URLs (hx-get, src, href); idFields flow into DOM
// ids and CSS anchor names. Checked recursively through nested structs
// and slices after a props value is built.
var (
	pathFields = map[string]bool{"URL": true, "FilterURL": true, "Href": true, "Src": true, "Thumb": true}
	idFields   = map[string]bool{"ID": true, "For": true}
)

// validateValue enforces the policy on a built value. Returns a
// user-facing reason or "".
func validateValue(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Struct:
		t := v.Type()
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			fv := v.Field(i)
			if fv.Kind() == reflect.String {
				s := fv.String()
				if s == "" {
					continue
				}
				if pathFields[f.Name] {
					if !strings.HasPrefix(s, "/") || strings.HasPrefix(s, "//") {
						return f.Name + " must be a same-origin path starting with /"
					}
				}
				if idFields[f.Name] && !identRe.MatchString(s) {
					return f.Name + " may only contain letters, digits, dashes and underscores"
				}
			}
			if msg := validateValue(fv); msg != "" {
				return msg
			}
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			if msg := validateValue(v.Index(i)); msg != "" {
				return msg
			}
		}
	}
	return ""
}
