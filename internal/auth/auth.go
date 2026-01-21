package auth

import (
	"context"
	"log/slog"
	"net/http"
)

type tokenSt interface {
	Check(ctx context.Context, value string) (string, error)
}

var (
	noCSRFUrls = map[string]struct{}{
		"/sign":             struct{}{},
		"/api/sign":         struct{}{},
		"/registration":     struct{}{},
		"/api/registration": struct{}{},
		"/test":             struct{}{},
		"/logout":           struct{}{},
	}
)

func GetValueFromCoockies(coockies []*http.Cookie) string {
	for _, c := range coockies {
		if c.Name == "session" {
			return c.Value
		}
	}
	return ""
}

func CheckACL(header string) bool {
	if _, ok := noCSRFUrls[header]; ok {
		return true
	}
	return false
}

type Key int

const (
	AuthUserId Key = 1
)

func AuthMiddleware(next http.Handler, jwtT tokenSt) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.InfoContext(r.Context(), "AuthMiddleware",
			slog.String("url", r.URL.Path),
		)
		if r.URL.Path == "/logout" {
			next.ServeHTTP(w, r)
			return
		}
		isACL := CheckACL(r.URL.Path)
		isAuth := false
		token := GetValueFromCoockies(r.Cookies())
		if token != "" {
			id, err := jwtT.Check(r.Context(), token)
			if err == nil {
				isAuth = true
				ctx := context.WithValue(r.Context(), AuthUserId, id)
				r = r.WithContext(ctx)
			}
		}

		if isACL {
			if isAuth {
				http.Redirect(w, r, "/profile", http.StatusFound)
				return
			} else {
				next.ServeHTTP(w, r)
				return
			}
		} else {
			if isAuth {
				next.ServeHTTP(w, r)
				return
			} else {
				http.Redirect(w, r, "/sign", http.StatusFound)
				return
			}
		}
	})
}
