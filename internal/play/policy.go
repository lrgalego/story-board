package play

import (
	"regexp"
	"strings"
)

// Attribute security policy. POST /play/* is reachable cross-site, so a
// rendered snippet must never be able to execute script: no event
// handlers, no script-ish URL schemes, no htmx JS escape hatches, and
// htmx endpoints must stay same-origin.
const (
	maxAttrs      = 16
	maxAttrKeyLen = 64
	maxAttrValLen = 1024
)

var schemeRe = regexp.MustCompile(`^\s*(javascript|data|vbscript)\s*:`)

var urlAttrs = map[string]bool{
	"hx-get": true, "hx-post": true, "hx-put": true, "hx-patch": true,
	"hx-delete": true, "href": true, "src": true, "action": true,
}

// checkAttr returns a user-facing reason when an attribute is not
// allowed, or "" when it is fine.
func checkAttr(key string, val any) string {
	k := strings.ToLower(strings.TrimSpace(key))
	if len(k) > maxAttrKeyLen {
		return "attribute name too long"
	}
	if strings.HasPrefix(k, "on") || strings.HasPrefix(k, "hx-on") {
		return "event-handler attributes (" + k + ") are not allowed in the playground"
	}
	switch k {
	case "style", "srcdoc", "formaction":
		return "the " + k + " attribute is not allowed in the playground"
	}

	s, isString := val.(string)
	if !isString {
		return ""
	}
	if len(s) > maxAttrValLen {
		return "attribute value too long"
	}
	low := strings.ToLower(s)
	if schemeRe.MatchString(low) {
		return "script-scheme URLs are not allowed in the playground"
	}
	if (k == "hx-vals" || k == "hx-headers") && strings.HasPrefix(strings.TrimSpace(low), "js:") {
		return "js:-prefixed " + k + " values are not allowed in the playground"
	}
	if urlAttrs[k] {
		trimmed := strings.TrimSpace(s)
		if !strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, "//") {
			return k + " must be a same-origin path starting with /"
		}
	}
	return ""
}
