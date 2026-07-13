// Package theme carries the user's light/dark preference through the
// request context so templates can render the correct class server-side.
package theme

import (
	"context"
	"net/http"
)

type ctxKey struct{}

const CookieName = "theme"

const (
	Light = "light"
	Dark  = "dark"
)

// Middleware reads the theme cookie into the request context.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := Light
		if c, err := r.Cookie(CookieName); err == nil && c.Value == Dark {
			t = Dark
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, t)))
	})
}

func FromContext(ctx context.Context) string {
	if t, ok := ctx.Value(ctxKey{}).(string); ok {
		return t
	}
	return Light
}

func IsDark(ctx context.Context) bool {
	return FromContext(ctx) == Dark
}
